package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"metal-grades-parser/internal/storage"

	"github.com/spf13/cobra"
)

var (
	outputFile string
	withHTML   bool
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Экспортирует данные в JSON файл",
	Run:   runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)

	exportCmd.Flags().StringVarP(&outputFile, "output", "o", "grades_export.json", "Имя выходного файла")
	exportCmd.Flags().BoolVar(&withHTML, "with-html", false, "Включить сырой HTML в экспорт")
}

type ExportData struct {
	TotalGrades  int                  `json:"total_grades"`
	ParsedGrades int                  `json:"parsed_grades"`
	Grades       []ExportGradeDetails `json:"grades"`
}

type ExportGradeDetails struct {
	GradeID              int               `json:"grade_id"`
	GradeTitle           string            `json:"grade_title"`
	GroupTitle           string            `json:"group_title"`
	MaterialTitle        string            `json:"material_title"`
	Classification       string            `json:"classification,omitempty"`
	Application          string            `json:"application,omitempty"`
	ChemicalComposition  map[string]string `json:"chemical_composition,omitempty"`
	MechanicalProperties *MechProps        `json:"mechanical_properties,omitempty"`
	PhysicalProperties   *PhysProps        `json:"physical_properties,omitempty"`
	Hardness             []HardnessRec     `json:"hardness,omitempty"`
	OperatingLimits      *OpLimits         `json:"operating_limits,omitempty"`
	RawHTML              string            `json:"raw_html,omitempty"`
}

type MechProps struct {
	TensileStrength string `json:"tensile_strength,omitempty"`
	YieldStrength   string `json:"yield_strength,omitempty"`
	Elongation      string `json:"elongation,omitempty"`
	ReductionOfArea string `json:"reduction_of_area,omitempty"`
	ImpactStrength  string `json:"impact_strength,omitempty"`
	HeatTreatment   string `json:"heat_treatment,omitempty"`
}

type PhysProps struct {
	Temperature          string `json:"temperature,omitempty"`
	ElasticModulus       string `json:"elastic_modulus,omitempty"`
	ThermalExpansion     string `json:"thermal_expansion,omitempty"`
	ThermalConductivity  string `json:"thermal_conductivity,omitempty"`
	Density              string `json:"density,omitempty"`
	SpecificHeat         string `json:"specific_heat,omitempty"`
	ElectricalResistance string `json:"electrical_resistance,omitempty"`
}

type HardnessRec struct {
	Condition string `json:"condition"`
	Value     string `json:"value"`
}

type OpLimits struct {
	Load        string `json:"load,omitempty"`
	Speed       string `json:"speed,omitempty"`
	LoadSpeed   string `json:"load_speed,omitempty"`
	Temperature string `json:"temperature,omitempty"`
}

func runExport(cmd *cobra.Command, args []string) {
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer store.Close()

	// Получаем все марки
	grades, err := store.GetAllGrades()
	if err != nil {
		log.Fatalf("Ошибка получения марок: %v", err)
	}

	total, parsed, _ := store.GetStats()

	export := ExportData{
		TotalGrades:  total,
		ParsedGrades: parsed,
		Grades:       make([]ExportGradeDetails, 0, len(grades)),
	}

	for _, g := range grades {
		details, err := store.GetGradeDetails(g.GradeID)

		exportGrade := ExportGradeDetails{
			GradeID:       g.GradeID,
			GradeTitle:    g.GradeTitle,
			GroupTitle:    g.GroupTitle,
			MaterialTitle: g.MaterialTitle,
		}

		if err == nil && details != nil {
			exportGrade.Classification = details.Classification
			exportGrade.Application = details.Application
			exportGrade.ChemicalComposition = details.ChemicalComposition

			if details.MechanicalProperties.TensileStrength != "" ||
				details.MechanicalProperties.YieldStrength != "" {
				exportGrade.MechanicalProperties = &MechProps{
					TensileStrength: details.MechanicalProperties.TensileStrength,
					YieldStrength:   details.MechanicalProperties.YieldStrength,
					Elongation:      details.MechanicalProperties.Elongation,
					ReductionOfArea: details.MechanicalProperties.ReductionOfArea,
					ImpactStrength:  details.MechanicalProperties.ImpactStrength,
					HeatTreatment:   details.MechanicalProperties.HeatTreatment,
				}
			}

			if details.PhysicalProperties.Density != "" {
				exportGrade.PhysicalProperties = &PhysProps{
					Temperature:          details.PhysicalProperties.Temperature,
					ElasticModulus:       details.PhysicalProperties.ElasticModulus,
					ThermalExpansion:     details.PhysicalProperties.ThermalExpansion,
					ThermalConductivity:  details.PhysicalProperties.ThermalConductivity,
					Density:              details.PhysicalProperties.Density,
					SpecificHeat:         details.PhysicalProperties.SpecificHeat,
					ElectricalResistance: details.PhysicalProperties.ElectricalResistance,
				}
			}

			for _, h := range details.Hardness {
				exportGrade.Hardness = append(exportGrade.Hardness, HardnessRec{
					Condition: h.Condition,
					Value:     h.Value,
				})
			}

			if details.OperatingLimits.Load != "" || details.OperatingLimits.Speed != "" {
				exportGrade.OperatingLimits = &OpLimits{
					Load:        details.OperatingLimits.Load,
					Speed:       details.OperatingLimits.Speed,
					LoadSpeed:   details.OperatingLimits.LoadSpeed,
					Temperature: details.OperatingLimits.Temperature,
				}
			}

			if withHTML {
				exportGrade.RawHTML = details.RawHTML
			}
		}

		export.Grades = append(export.Grades, exportGrade)
	}

	// Записываем в файл
	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Ошибка создания файла: %v", err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(export); err != nil {
		log.Fatalf("Ошибка записи JSON: %v", err)
	}

	fmt.Printf("Экспортировано в %s\n", outputFile)
	fmt.Printf("Всего марок: %d, с деталями: %d\n", total, parsed)
}

