package cmd

import (
	"fmt"
	"log"

	"metal-grades-parser/internal/storage"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Показывает статистику по базе данных",
	Run:   runStats,
}

func init() {
	rootCmd.AddCommand(statsCmd)
}

func runStats(cmd *cobra.Command, args []string) {
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer store.Close()

	total, parsed, err := store.GetStats()
	if err != nil {
		log.Fatalf("Ошибка получения статистики: %v", err)
	}

	fmt.Println("=== Статистика базы данных ===")
	fmt.Printf("Всего марок:      %d\n", total)
	fmt.Printf("Пропарсено:       %d\n", parsed)
	fmt.Printf("Не пропарсено:    %d\n", total-parsed)

	if total > 0 {
		fmt.Printf("Прогресс:         %.1f%%\n", float64(parsed)/float64(total)*100)
	}
}

