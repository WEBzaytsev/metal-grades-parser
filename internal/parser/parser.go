package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"metal-grades-parser/internal/models"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
	"golang.org/x/time/rate"
)

const (
	// API endpoints - найдены при анализе сетевых запросов
	baseURL      = "https://metal-calculator.ru"
	apiGradesURL = baseURL + "/api/grades?access_token=Fs8fj5bF21&license_key=undefined&partner_key=4HKJKR9922"

	// URL главной страницы (iframe контент загружается отсюда)
	mainPageURL = baseURL + "/"
)

// silentErrorLog фильтрует некритичные ошибки Chrome DevTools Protocol
func silentErrorLog(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	// Игнорируем известные некритичные ошибки совместимости версий CDP
	ignoredPatterns := []string{
		"IPAddressSpace",
		"cookiePart",
		"partitionKey",
		"ClientNavigationReason",
		"unmarshal event",
	}
	for _, pattern := range ignoredPatterns {
		if strings.Contains(msg, pattern) {
			return // Подавляем
		}
	}
	// Остальные ошибки логируем
	log.Printf("CDP ERROR: %s", msg)
}

// Parser - парсер марочника металлов
type Parser struct {
	client      *http.Client
	rateLimiter *rate.Limiter
	userAgent   string

	// Chromedp контекст для рендеринга SPA
	browserCtx    context.Context
	browserCancel context.CancelFunc
}

// NewParser создает новый парсер с rate limiting
func NewParser() *Parser {
	return &Parser{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		// 1 запрос в 2 секунды для headless browser
		rateLimiter: rate.NewLimiter(rate.Every(2*time.Second), 1),
		userAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

// InitBrowser инициализирует headless Chrome
func (p *Parser) InitBrowser(headless bool) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.UserAgent(p.userAgent),
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	// Подавляем некритичные ошибки Chrome DevTools Protocol (IPAddressSpace, cookiePartitionKey и т.д.)
	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithErrorf(silentErrorLog))

	p.browserCtx = ctx
	p.browserCancel = cancel

	// Открываем главную страницу и ждем загрузки
	log.Println("Инициализация браузера и загрузка главной страницы...")
	err := chromedp.Run(ctx,
		chromedp.Navigate(mainPageURL),
		chromedp.WaitVisible(`iframe#app-mcalc`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
	)
	if err != nil {
		cancel()
		return fmt.Errorf("init browser: %w", err)
	}

	log.Println("Браузер инициализирован")
	return nil
}

// CloseBrowser закрывает браузер
func (p *Parser) CloseBrowser() {
	if p.browserCancel != nil {
		p.browserCancel()
	}
}

// FetchGradesTree получает дерево всех материалов и марок через API
func (p *Parser) FetchGradesTree(ctx context.Context) (*models.APIResponse, error) {
	p.rateLimiter.Wait(ctx)

	req, err := http.NewRequestWithContext(ctx, "GET", apiGradesURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch grades: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var apiResp models.APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	log.Printf("Получено: %d групп, %d материалов, %d марок",
		len(apiResp.MaterialGroups), len(apiResp.Materials), len(apiResp.Grades))

	return &apiResp, nil
}

// FetchGradeDetailsBrowser получает детали марки через headless browser
// groupID, materialID, gradeID - идентификаторы для навигации в SPA
func (p *Parser) FetchGradeDetailsBrowser(ctx context.Context, g GradeWithPath) (*models.GradeDetails, error) {
	if p.browserCtx == nil {
		return nil, fmt.Errorf("browser not initialized, call InitBrowser first")
	}

	p.rateLimiter.Wait(ctx)

	// URL хэш для навигации внутри SPA iframe
	// Формат: #/info/steels/groups/{groupID}/materials/{materialID}/grades/{gradeID}
	targetHash := fmt.Sprintf("#/info/steels/groups/%d/materials/%d/grades/%d",
		g.GroupID, g.MaterialID, g.GradeID)

	log.Printf("Загрузка марки %s (ID: %d)...", g.GradeTitle, g.GradeID)

	var html string
	err := chromedp.Run(p.browserCtx,
		// Выполняем навигацию внутри iframe через JavaScript
		chromedp.Evaluate(fmt.Sprintf(`
			(function() {
				var iframe = document.querySelector('iframe#app-mcalc');
				if (iframe && iframe.contentWindow) {
					iframe.contentWindow.location.hash = '%s';
					return true;
				}
				return false;
			})()
		`, targetHash), nil),

		// Ждем загрузки контента марки
		chromedp.Sleep(2*time.Second),

		// Извлекаем HTML из iframe
		chromedp.Evaluate(`
			(function() {
				var iframe = document.querySelector('iframe#app-mcalc');
				if (iframe && iframe.contentDocument) {
					var content = iframe.contentDocument.querySelector('.grade-details, [data-region="grade:details"]');
					if (content) return content.outerHTML;
					// Fallback: весь контент приложения
					var app = iframe.contentDocument.querySelector('.app-content, .app-content-wrap');
					if (app) return app.outerHTML;
				}
				return '';
			})()
		`, &html),
	)

	if err != nil {
		return nil, fmt.Errorf("fetch grade %d: %w", g.GradeID, err)
	}

	if html == "" {
		log.Printf("Предупреждение: пустой HTML для марки %s (ID: %d)", g.GradeTitle, g.GradeID)
		return &models.GradeDetails{
			GradeID:    g.GradeID,
			GradeTitle: g.GradeTitle,
		}, nil
	}

	// Парсим HTML
	details, err := p.parseGradeHTMLString(html, g.GradeID, g.GradeTitle)
	if err != nil {
		return nil, fmt.Errorf("parse HTML for grade %d: %w", g.GradeID, err)
	}

	return details, nil
}

// FetchGradeDetailsBrowserDirect - альтернативный метод через полную навигацию
func (p *Parser) FetchGradeDetailsBrowserDirect(ctx context.Context, g GradeWithPath) (*models.GradeDetails, error) {
	if p.browserCtx == nil {
		return nil, fmt.Errorf("browser not initialized")
	}

	p.rateLimiter.Wait(ctx)

	log.Printf("Загрузка марки %s (ID: %d) прямым методом...", g.GradeTitle, g.GradeID)

	var html string

	// Создаем новый таб для этой марки
	tabCtx, cancel := chromedp.NewContext(p.browserCtx)
	defer cancel()

	err := chromedp.Run(tabCtx,
		chromedp.Navigate(mainPageURL),
		chromedp.WaitVisible(`iframe#app-mcalc`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),

		// Навигация к марке
		chromedp.Evaluate(fmt.Sprintf(`
			(function() {
				var iframe = document.querySelector('iframe#app-mcalc');
				if (iframe && iframe.contentWindow) {
					iframe.contentWindow.location.hash = '#/info/steels/groups/%d/materials/%d/grades/%d';
					return true;
				}
				return false;
			})()
		`, g.GroupID, g.MaterialID, g.GradeID), nil),

		chromedp.Sleep(3*time.Second),

		// Получаем HTML
		chromedp.Evaluate(`
			(function() {
				var iframe = document.querySelector('iframe#app-mcalc');
				if (iframe && iframe.contentDocument) {
					var content = iframe.contentDocument.querySelector('.grade-details, [data-region="grade:details"], .app-content');
					if (content) return content.outerHTML;
				}
				return '';
			})()
		`, &html),
	)

	if err != nil {
		return nil, fmt.Errorf("direct fetch grade %d: %w", g.GradeID, err)
	}

	if html == "" {
		return &models.GradeDetails{
			GradeID:    g.GradeID,
			GradeTitle: g.GradeTitle,
		}, nil
	}

	return p.parseGradeHTMLString(html, g.GradeID, g.GradeTitle)
}

// parseGradeHTMLString парсит HTML строку
func (p *Parser) parseGradeHTMLString(html string, gradeID int, gradeTitle string) (*models.GradeDetails, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	details := &models.GradeDetails{
		GradeID:             gradeID,
		GradeTitle:          gradeTitle,
		ChemicalComposition: make(map[string]string),
	}

	// Парсим классификацию и применение из таблицы
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		s.Find("tr").Each(func(j int, row *goquery.Selection) {
			cells := row.Find("td")
			if cells.Length() >= 2 {
				label := strings.TrimSpace(cells.First().Text())
				value := strings.TrimSpace(cells.Last().Text())

				switch label {
				case "Классификация":
					details.Classification = value
				case "Применение":
					details.Application = value
				case "Марка":
					if details.GradeTitle == "" {
						details.GradeTitle = value
					}
				}
			}
		})
	})

	// Парсим химический состав
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Химический состав") || strings.Contains(text, "химический состав") {
			headers := []string{}
			values := []string{}

			rows := s.Find("tr")
			rows.Each(func(j int, row *goquery.Selection) {
				if j == 0 {
					// Заголовки - первая строка таблицы химсостава
					row.Find("td, th").Each(func(k int, cell *goquery.Selection) {
						h := strings.TrimSpace(cell.Text())
						headers = append(headers, h)
					})
				} else if j == 1 && len(headers) > 0 {
					// Значения
					row.Find("td").Each(func(k int, cell *goquery.Selection) {
						values = append(values, strings.TrimSpace(cell.Text()))
					})
				}
			})

			// Записываем химсостав
			for k, h := range headers {
				if k < len(values) && isChemicalElement(h) {
					details.ChemicalComposition[h] = values[k]
				}
			}
		}
	})

	// Если не нашли по заголовку, ищем по типичным элементам
	if len(details.ChemicalComposition) == 0 {
		doc.Find("table").Each(func(i int, s *goquery.Selection) {
			headers := []string{}
			values := []string{}

			s.Find("tr").Each(func(j int, row *goquery.Selection) {
				if j == 0 {
					row.Find("td, th").Each(func(k int, cell *goquery.Selection) {
						headers = append(headers, strings.TrimSpace(cell.Text()))
					})
				} else if j == 1 && len(headers) > 0 {
					row.Find("td").Each(func(k int, cell *goquery.Selection) {
						values = append(values, strings.TrimSpace(cell.Text()))
					})
				}
			})

			if containsChemicalElements(headers) && len(values) > 0 {
				for k, h := range headers {
					if k < len(values) && isChemicalElement(h) {
						details.ChemicalComposition[h] = values[k]
					}
				}
			}
		})
	}

	// Парсим механические свойства
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Механические свойства") || strings.Contains(text, "σв") {
			rows := s.Find("tr")
			if rows.Length() >= 3 {
				// Третья строка обычно содержит значения
				dataRow := rows.Eq(2)
				cells := dataRow.Find("td")
				values := []string{}
				cells.Each(func(k int, cell *goquery.Selection) {
					values = append(values, strings.TrimSpace(cell.Text()))
				})

				// Ищем значения (обычно начиная с 4-й колонки)
				for k, v := range values {
					if isNumericRange(v) {
						switch k {
						case 3:
							details.MechanicalProperties.TensileStrength = v
						case 4:
							details.MechanicalProperties.YieldStrength = v
						case 5:
							details.MechanicalProperties.Elongation = v
						case 6:
							details.MechanicalProperties.ReductionOfArea = v
						case 7:
							details.MechanicalProperties.ImpactStrength = v
						}
					}
				}
			}
		}
	})

	// Парсим твердость
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Твердость") || strings.Contains(text, "HB") {
			s.Find("tr").Each(func(j int, row *goquery.Selection) {
				cells := row.Find("td")
				if cells.Length() >= 2 {
					condition := strings.TrimSpace(cells.First().Text())
					value := strings.TrimSpace(cells.Last().Text())
					if strings.Contains(condition, "Твердость") && value != "" {
						details.Hardness = append(details.Hardness, models.HardnessRecord{
							Condition: condition,
							Value:     value,
						})
					}
				}
			})
		}
	})

	// Парсим физические свойства (плотность)
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Физические свойства") || strings.Contains(text, "кг/м") {
			rows := s.Find("tr")
			if rows.Length() >= 3 {
				dataRow := rows.Eq(2)
				cells := dataRow.Find("td")
				cells.Each(func(k int, cell *goquery.Selection) {
					v := strings.TrimSpace(cell.Text())
					// Плотность обычно 4-значное число
					if matched, _ := regexp.MatchString(`^\d{3,5}$`, v); matched {
						if k == 0 {
							details.PhysicalProperties.Temperature = v
						} else if k == 4 {
							details.PhysicalProperties.Density = v
						}
					}
				})
			}
		}
	})

	// Парсим предельные режимы работы
	doc.Find("table").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Предельные режимы") || strings.Contains(text, "Нагрузка") && strings.Contains(text, "Скорость") {
			rows := s.Find("tr")
			if rows.Length() >= 3 {
				dataRow := rows.Eq(2)
				cells := dataRow.Find("td")
				values := []string{}
				cells.Each(func(k int, cell *goquery.Selection) {
					values = append(values, strings.TrimSpace(cell.Text()))
				})

				if len(values) >= 4 {
					details.OperatingLimits.Load = values[0]
					details.OperatingLimits.Speed = values[1]
					details.OperatingLimits.LoadSpeed = values[2]
					details.OperatingLimits.Temperature = values[3]
				}
			}
		}
	})

	// Сохраняем сырой HTML (обрезанный)
	if len(html) > 15000 {
		details.RawHTML = html[:15000] + "...[truncated]"
	} else {
		details.RawHTML = html
	}

	return details, nil
}

// Вспомогательные функции

func containsChemicalElements(headers []string) bool {
	elements := []string{"Fe", "Si", "Mn", "Al", "Cu", "Mg", "Zn", "C", "Cr", "Ni", "Mo", "V", "Ti", "Sn", "Pb", "Sb"}
	count := 0
	for _, h := range headers {
		for _, e := range elements {
			if strings.EqualFold(strings.TrimSpace(h), e) {
				count++
			}
		}
	}
	return count >= 2
}

func isChemicalElement(s string) bool {
	elements := []string{"Fe", "Si", "Mn", "Al", "Cu", "Mg", "Zn", "Sb", "Sn", "Pb",
		"C", "Cr", "Ni", "Mo", "V", "Ti", "W", "Co", "Nb", "B", "N", "S", "P", "As",
		"Bi", "Ag", "Be", "Cd", "Zr", "Ca", "Ce", "La", "Примесей"}
	s = strings.TrimSpace(s)
	for _, e := range elements {
		if strings.EqualFold(s, e) {
			return true
		}
	}
	return false
}

func isNumericRange(s string) bool {
	// Проверяет строки типа "85-95", "32-46", "0.3-0.7", "до 0.5"
	matched, _ := regexp.MatchString(`^[\d.,]+-[\d.,]+$|^\d+\.?\d*$|^до\s+[\d.,]+$|^≤[\d.,]+$`, s)
	return matched
}

// BuildTree строит дерево для удобной навигации
func BuildTree(resp *models.APIResponse) map[int]map[int][]models.Grade {
	// group_id -> material_id -> []Grade
	tree := make(map[int]map[int][]models.Grade)

	// Создаем маппинги
	materialToGroup := make(map[int]int)
	for _, m := range resp.Materials {
		materialToGroup[m.ID] = m.MaterialGroupID
	}

	// Группируем марки по материалам и группам
	for _, grade := range resp.Grades {
		groupID := materialToGroup[grade.MaterialID]
		materialID := grade.MaterialID

		if tree[groupID] == nil {
			tree[groupID] = make(map[int][]models.Grade)
		}
		tree[groupID][materialID] = append(tree[groupID][materialID], grade)
	}

	return tree
}

// GetGroupName возвращает название группы по ID
func GetGroupName(resp *models.APIResponse, groupID int) string {
	for _, g := range resp.MaterialGroups {
		if g.ID == groupID {
			return g.Title
		}
	}
	return ""
}

// GetMaterialName возвращает название материала по ID
func GetMaterialName(resp *models.APIResponse, materialID int) string {
	for _, m := range resp.Materials {
		if m.ID == materialID {
			return m.Title
		}
	}
	return ""
}

// GetMaterialGroupID возвращает ID группы для материала
func GetMaterialGroupID(resp *models.APIResponse, materialID int) int {
	for _, m := range resp.Materials {
		if m.ID == materialID {
			return m.MaterialGroupID
		}
	}
	return 0
}

// GradeWithPath - марка с полным путём для парсера
type GradeWithPath struct {
	GradeID       int
	GradeTitle    string
	MaterialID    int
	MaterialTitle string
	GroupID       int
	GroupTitle    string
}
