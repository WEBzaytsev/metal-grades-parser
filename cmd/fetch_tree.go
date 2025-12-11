package cmd

import (
	"context"
	"log"

	"metal-grades-parser/internal/parser"
	"metal-grades-parser/internal/storage"

	"github.com/spf13/cobra"
)

var fetchTreeCmd = &cobra.Command{
	Use:   "fetch-tree",
	Short: "Загружает структуру марочника (группы, материалы, марки) через API",
	Long: `Загружает дерево материалов из API /api/grades:
- Группы материалов (Алюминий, Бронза, Сталь и т.д.)
- Материалы (Алюминиевый антифрикционный сплав и т.д.)
- Марки (АСМ, Д16, 12Х18Н10Т и т.д.)

Данные сохраняются в SQLite базу данных.`,
	Run: runFetchTree,
}

func init() {
	rootCmd.AddCommand(fetchTreeCmd)
}

func runFetchTree(cmd *cobra.Command, args []string) {
	ctx := context.Background()

	// Открываем БД
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer store.Close()

	// Создаем парсер
	p := parser.NewParser()

	// Загружаем дерево
	log.Println("Загрузка структуры марочника...")
	resp, err := p.FetchGradesTree(ctx)
	if err != nil {
		log.Fatalf("Ошибка загрузки: %v", err)
	}

	// Сохраняем группы
	log.Printf("Сохранение %d групп материалов...", len(resp.MaterialGroups))
	if err := store.SaveMaterialGroups(resp.MaterialGroups); err != nil {
		log.Fatalf("Ошибка сохранения групп: %v", err)
	}

	// Сохраняем материалы
	log.Printf("Сохранение %d материалов...", len(resp.Materials))
	if err := store.SaveMaterials(resp.Materials); err != nil {
		log.Fatalf("Ошибка сохранения материалов: %v", err)
	}

	// Сохраняем марки
	log.Printf("Сохранение %d марок...", len(resp.Grades))
	if err := store.SaveGrades(resp.Grades); err != nil {
		log.Fatalf("Ошибка сохранения марок: %v", err)
	}

	log.Println("Структура успешно загружена!")

	// Показываем статистику по группам
	log.Println("\n=== Группы материалов ===")
	tree := parser.BuildTree(resp)
	for groupID, materials := range tree {
		groupName := parser.GetGroupName(resp, groupID)
		totalGrades := 0
		for _, grades := range materials {
			totalGrades += len(grades)
		}
		log.Printf("  %s: %d материалов, %d марок", groupName, len(materials), totalGrades)
	}
}

