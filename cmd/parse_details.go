package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"metal-grades-parser/internal/parser"
	"metal-grades-parser/internal/storage"

	"github.com/spf13/cobra"
)

var (
	limit      int
	gradeID    int
	groupID    int
	continueOn bool
)

var parseDetailsCmd = &cobra.Command{
	Use:   "parse-details",
	Short: "Парсит детальную информацию о марках через headless Chrome",
	Long: `Парсит детальную информацию о марках металлов:
- Химический состав
- Механические свойства  
- Физические свойства
- Твердость
- Предельные режимы работы

Требуется установленный Google Chrome.

ВАЖНО: Данные загружаются из SPA приложения, поэтому используется 
headless Chrome для рендеринга страниц.`,
	Run: runParseDetails,
}

func init() {
	rootCmd.AddCommand(parseDetailsCmd)

	parseDetailsCmd.Flags().IntVarP(&limit, "limit", "l", 0, "Максимальное количество марок для парсинга (0 = все)")
	parseDetailsCmd.Flags().IntVarP(&gradeID, "grade", "g", 0, "Парсить только указанную марку по ID")
	parseDetailsCmd.Flags().IntVar(&groupID, "group", 0, "Парсить только марки из указанной группы")
	parseDetailsCmd.Flags().BoolVar(&continueOn, "continue", true, "Продолжить с непропарсенных марок")
}

func runParseDetails(cmd *cobra.Command, args []string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработка сигналов для graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("\nПолучен сигнал остановки, завершение...")
		cancel()
	}()

	// Открываем БД
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer store.Close()

	// Проверяем что есть марки в БД
	total, parsed, err := store.GetStats()
	if err != nil {
		log.Fatalf("Ошибка получения статистики: %v", err)
	}

	if total == 0 {
		log.Fatal("В базе нет марок! Сначала выполните: metal-grades-parser fetch-tree")
	}

	log.Printf("В базе: %d марок, из них пропарсено: %d", total, parsed)

	// Получаем марки для парсинга
	var grades []storage.GradeWithPath
	if gradeID > 0 {
		// Парсим конкретную марку
		allGrades, err := store.GetAllGrades()
		if err != nil {
			log.Fatalf("Ошибка получения марок: %v", err)
		}
		for _, g := range allGrades {
			if g.GradeID == gradeID {
				grades = append(grades, g)
				break
			}
		}
		if len(grades) == 0 {
			log.Fatalf("Марка с ID %d не найдена", gradeID)
		}
	} else if continueOn {
		// Только непропарсенные
		grades, err = store.GetUnparsedGrades()
		if err != nil {
			log.Fatalf("Ошибка получения непропарсенных марок: %v", err)
		}
	} else {
		// Все марки
		grades, err = store.GetAllGrades()
		if err != nil {
			log.Fatalf("Ошибка получения марок: %v", err)
		}
	}

	// Фильтр по группе
	if groupID > 0 {
		var filtered []storage.GradeWithPath
		for _, g := range grades {
			if g.GroupID == groupID {
				filtered = append(filtered, g)
			}
		}
		grades = filtered
	}

	if len(grades) == 0 {
		log.Println("Нет марок для парсинга")
		return
	}

	// Применяем лимит
	if limit > 0 && len(grades) > limit {
		grades = grades[:limit]
	}

	log.Printf("Будет пропарсено: %d марок", len(grades))

	// Создаем парсер
	p := parser.NewParser()

	// Инициализируем браузер
	log.Println("Инициализация Chrome...")
	if err := p.InitBrowser(headless); err != nil {
		log.Fatalf("Ошибка инициализации браузера: %v", err)
	}
	defer p.CloseBrowser()

	// Конвертируем типы
	parserGrades := make([]parser.GradeWithPath, len(grades))
	for i, g := range grades {
		parserGrades[i] = parser.GradeWithPath{
			GradeID:       g.GradeID,
			GradeTitle:    g.GradeTitle,
			MaterialID:    g.MaterialID,
			MaterialTitle: g.MaterialTitle,
			GroupID:       g.GroupID,
			GroupTitle:    g.GroupTitle,
		}
	}

	// Парсим марки
	successCount := 0
	errorCount := 0
	startTime := time.Now()

	for i, g := range parserGrades {
		select {
		case <-ctx.Done():
			log.Println("Парсинг прерван")
			goto done
		default:
		}

		log.Printf("[%d/%d] Парсинг: %s (%s > %s)",
			i+1, len(parserGrades), g.GradeTitle, g.GroupTitle, g.MaterialTitle)

		details, err := p.FetchGradeDetailsBrowser(ctx, g)
		if err != nil {
			log.Printf("  Ошибка: %v", err)
			errorCount++
			continue
		}

		// Сохраняем детали
		storageDetails := &storage.GradeDetails{
			GradeID:             details.GradeID,
			GradeTitle:          details.GradeTitle,
			Classification:      details.Classification,
			Application:         details.Application,
			ChemicalComposition: details.ChemicalComposition,
			MechanicalProperties: storage.MechanicalProps{
				TensileStrength: details.MechanicalProperties.TensileStrength,
				YieldStrength:   details.MechanicalProperties.YieldStrength,
				Elongation:      details.MechanicalProperties.Elongation,
				ReductionOfArea: details.MechanicalProperties.ReductionOfArea,
				ImpactStrength:  details.MechanicalProperties.ImpactStrength,
				HeatTreatment:   details.MechanicalProperties.HeatTreatment,
			},
			PhysicalProperties: storage.PhysicalProps{
				Temperature:          details.PhysicalProperties.Temperature,
				ElasticModulus:       details.PhysicalProperties.ElasticModulus,
				ThermalExpansion:     details.PhysicalProperties.ThermalExpansion,
				ThermalConductivity:  details.PhysicalProperties.ThermalConductivity,
				Density:              details.PhysicalProperties.Density,
				SpecificHeat:         details.PhysicalProperties.SpecificHeat,
				ElectricalResistance: details.PhysicalProperties.ElectricalResistance,
			},
			RawHTML: details.RawHTML,
		}

		// Конвертируем hardness и operating limits
		for _, h := range details.Hardness {
			storageDetails.Hardness = append(storageDetails.Hardness, storage.HardnessRecord{
				Condition: h.Condition,
				Value:     h.Value,
			})
		}
		storageDetails.OperatingLimits = storage.OperatingLimits{
			Load:        details.OperatingLimits.Load,
			Speed:       details.OperatingLimits.Speed,
			LoadSpeed:   details.OperatingLimits.LoadSpeed,
			Temperature: details.OperatingLimits.Temperature,
		}

		if err := store.SaveGradeDetails(storageDetails); err != nil {
			log.Printf("  Ошибка сохранения: %v", err)
			errorCount++
			continue
		}

		successCount++

		// Показываем что нашли
		if details.Classification != "" {
			log.Printf("  Классификация: %s", details.Classification)
		}
		if len(details.ChemicalComposition) > 0 {
			log.Printf("  Химсостав: %d элементов", len(details.ChemicalComposition))
		}
		if details.PhysicalProperties.Density != "" {
			log.Printf("  Плотность: %s кг/м³", details.PhysicalProperties.Density)
		}
	}

done:
	elapsed := time.Since(startTime)
	log.Printf("\n=== Результат ===")
	log.Printf("Успешно: %d, Ошибок: %d", successCount, errorCount)
	log.Printf("Время: %v (%.1f сек/марку)", elapsed, elapsed.Seconds()/float64(successCount+errorCount))
}

// Типы для storage (дублируем чтобы избежать циклических зависимостей)
type GradeWithPath = storage.GradeWithPath

