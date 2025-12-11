package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	dbPath   string
	headless bool
)

var rootCmd = &cobra.Command{
	Use:   "metal-grades-parser",
	Short: "Парсер марочника металлов с сайта metal-calculator.ru",
	Long: `Парсер для извлечения информации о марках металлов, сплавов и их характеристик.

Данные извлекаются из:
- API /api/grades - структура дерева (группы -> материалы -> марки)  
- SPA приложение - детальная информация о каждой марке (через headless Chrome)

Примеры использования:
  # Загрузить структуру (группы, материалы, марки)
  metal-grades-parser fetch-tree

  # Парсить детали марок (требуется Chrome)
  metal-grades-parser parse-details --limit 10

  # Показать статистику
  metal-grades-parser stats

  # Экспорт в JSON
  metal-grades-parser export --output grades.json`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dbPath, "db", "d", "grades.db", "Путь к SQLite базе данных")
	rootCmd.PersistentFlags().BoolVar(&headless, "headless", true, "Запускать Chrome в headless режиме")
}

