package models

// APIResponse - ответ от /api/grades
type APIResponse struct {
	Grades         []Grade         `json:"grades"`
	Materials      []Material      `json:"materials"`
	MaterialGroups []MaterialGroup `json:"material_groups"`
}

// MaterialGroup - группа материалов (Алюминий, Бронза, Сталь и т.д.)
type MaterialGroup struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Material - тип материала (Алюминиевый антифрикционный сплав, Алюминиевый деформируемый сплав и т.д.)
type Material struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	MaterialGroupID int    `json:"material_group_id"`
}

// Grade - марка материала (АСМ, Д16, 12Х18Н10Т и т.д.)
type Grade struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	MaterialID int    `json:"material_id"`
}

// GradeWithPath - марка с полным путём (группа -> материал -> марка)
type GradeWithPath struct {
	GradeID       int    `json:"grade_id"`
	GradeTitle    string `json:"grade_title"`
	MaterialID    int    `json:"material_id"`
	MaterialTitle string `json:"material_title"`
	GroupID       int    `json:"group_id"`
	GroupTitle    string `json:"group_title"`
}

// GradeDetails - детальная информация о марке
type GradeDetails struct {
	GradeID        int    `json:"grade_id"`
	GradeTitle     string `json:"grade_title"`
	Classification string `json:"classification"`
	Application    string `json:"application"`

	// Химический состав
	ChemicalComposition map[string]string `json:"chemical_composition"`

	// Механические свойства
	MechanicalProperties MechanicalProps `json:"mechanical_properties"`

	// Физические свойства
	PhysicalProperties PhysicalProps `json:"physical_properties"`

	// Твердость
	Hardness []HardnessRecord `json:"hardness"`

	// Предельные режимы работы
	OperatingLimits OperatingLimits `json:"operating_limits"`

	// Сырой HTML для отладки
	RawHTML string `json:"raw_html,omitempty"`
}

type MechanicalProps struct {
	TensileStrength string `json:"tensile_strength"` // σв - Предел прочности
	YieldStrength   string `json:"yield_strength"`   // σT - Предел текучести
	Elongation      string `json:"elongation"`       // δ5 - Относительное удлинение
	ReductionOfArea string `json:"reduction_of_area"` // ψ - Относительное сужение
	ImpactStrength  string `json:"impact_strength"`  // KCU - Ударная вязкость
	HeatTreatment   string `json:"heat_treatment"`   // Термообработка
}

type PhysicalProps struct {
	Temperature          string `json:"temperature"`           // T - Температура
	ElasticModulus       string `json:"elastic_modulus"`       // E - Модуль упругости
	ThermalExpansion     string `json:"thermal_expansion"`     // α - ТКЛР
	ThermalConductivity  string `json:"thermal_conductivity"`  // λ - Теплопроводность
	Density              string `json:"density"`               // ρ - Плотность
	SpecificHeat         string `json:"specific_heat"`         // C - Удельная теплоемкость
	ElectricalResistance string `json:"electrical_resistance"` // R - Электросопротивление
}

type HardnessRecord struct {
	Condition string `json:"condition"` // Состояние (после отжига, горячекатаный и т.д.)
	Value     string `json:"value"`     // Значение HB
}

// OperatingLimits - предельные режимы работы
type OperatingLimits struct {
	Load        string `json:"load"`        // Нагрузка МПа
	Speed       string `json:"speed"`       // Скорость м/с
	LoadSpeed   string `json:"load_speed"`  // Нагрузка * Скорость
	Temperature string `json:"temperature"` // Температура
}
