package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"metal-grades-parser/internal/storage"

	"github.com/spf13/cobra"
)

var (
	outputDir string
	flat      bool
)

var exportHTMLCmd = &cobra.Command{
	Use:   "export-html",
	Short: "Экспортирует марки в отдельные HTML файлы",
	Long: `Экспортирует каждую марку как отдельный HTML файл.

По умолчанию создаёт структуру директорий:
  output/
  ├── Алюминий/
  │   ├── Алюминиевый антифрикционный сплав/
  │   │   ├── АСМ.html
  │   │   └── ...

С флагом --flat все файлы в одной папке:
  output/
  ├── Алюминий_Алюминиевый антифрикционный сплав_АСМ.html
  └── ...`,
	Run: runExportHTML,
}

func init() {
	rootCmd.AddCommand(exportHTMLCmd)

	exportHTMLCmd.Flags().StringVarP(&outputDir, "output", "o", "html_export", "Директория для экспорта")
	exportHTMLCmd.Flags().BoolVar(&flat, "flat", false, "Все файлы в одной папке (без поддиректорий)")
}

func runExportHTML(cmd *cobra.Command, args []string) {
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer store.Close()

	grades, err := store.GetAllGrades()
	if err != nil {
		log.Fatalf("Ошибка получения марок: %v", err)
	}

	// Создаём корневую директорию
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Ошибка создания директории: %v", err)
	}

	exported := 0
	skipped := 0

	for _, g := range grades {
		details, err := store.GetGradeDetails(g.GradeID)
		if err != nil || details == nil || details.RawHTML == "" {
			skipped++
			continue
		}

		// Формируем путь к файлу
		var filePath string
		if flat {
			fileName := sanitizeFileName(fmt.Sprintf("%s_%s_%s.html",
				g.GroupTitle, g.MaterialTitle, g.GradeTitle))
			filePath = filepath.Join(outputDir, fileName)
		} else {
			groupDir := sanitizeFileName(g.GroupTitle)
			materialDir := sanitizeFileName(g.MaterialTitle)
			fileName := sanitizeFileName(g.GradeTitle) + ".html"

			dirPath := filepath.Join(outputDir, groupDir, materialDir)
			if err := os.MkdirAll(dirPath, 0755); err != nil {
				log.Printf("Ошибка создания директории %s: %v", dirPath, err)
				continue
			}
			filePath = filepath.Join(dirPath, fileName)
		}

		// Формируем полный HTML документ
		html := buildHTMLDocument(g, details)

		if err := os.WriteFile(filePath, []byte(html), 0644); err != nil {
			log.Printf("Ошибка записи %s: %v", filePath, err)
			continue
		}

		exported++
	}

	fmt.Printf("Экспортировано: %d файлов в %s\n", exported, outputDir)
	fmt.Printf("Пропущено (нет HTML): %d\n", skipped)
}

// buildHTMLDocument создаёт полный HTML документ
func buildHTMLDocument(g storage.GradeWithPath, details *storage.GradeDetails) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s - %s</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: #f5f5f5;
        }
        .header {
            background: #2c3e50;
            color: white;
            padding: 20px;
            border-radius: 8px;
            margin-bottom: 20px;
        }
        .header h1 { margin: 0 0 10px 0; }
        .breadcrumb {
            color: #bdc3c7;
            font-size: 14px;
        }
        .content {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        table {
            width: 100%%;
            border-collapse: collapse;
            margin: 15px 0;
        }
        th, td {
            border: 1px solid #ddd;
            padding: 10px;
            text-align: left;
        }
        th {
            background: #3498db;
            color: white;
        }
        tr:nth-child(even) { background: #f9f9f9; }
        .meta {
            color: #666;
            font-size: 12px;
            margin-top: 20px;
            padding-top: 20px;
            border-top: 1px solid #eee;
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>%s</h1>
        <div class="breadcrumb">%s → %s</div>
    </div>
    <div class="content">
        %s
    </div>
    <div class="meta">
        ID марки: %d | Источник: metal-calculator.ru
    </div>
</body>
</html>`,
		g.GradeTitle, g.MaterialTitle,
		g.GradeTitle,
		g.GroupTitle, g.MaterialTitle,
		details.RawHTML,
		g.GradeID)
}

// sanitizeFileName очищает имя файла от недопустимых символов
func sanitizeFileName(name string) string {
	// Убираем недопустимые символы для Windows/Unix
	re := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	name = re.ReplaceAllString(name, "_")

	// Убираем пробелы в начале/конце и множественные пробелы
	name = strings.TrimSpace(name)
	name = regexp.MustCompile(`\s+`).ReplaceAllString(name, " ")

	// Ограничиваем длину
	if len(name) > 100 {
		name = name[:100]
	}

	return name
}

