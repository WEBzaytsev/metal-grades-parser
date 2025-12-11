package storage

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
	GradeID              int               `json:"grade_id"`
	GradeTitle           string            `json:"grade_title"`
	Classification       string            `json:"classification"`
	Application          string            `json:"application"`
	ChemicalComposition  map[string]string `json:"chemical_composition"`
	MechanicalProperties MechanicalProps   `json:"mechanical_properties"`
	PhysicalProperties   PhysicalProps     `json:"physical_properties"`
	Hardness             []HardnessRecord  `json:"hardness"`
	OperatingLimits      OperatingLimits   `json:"operating_limits"`
	RawHTML              string            `json:"raw_html,omitempty"`
}

type MechanicalProps struct {
	TensileStrength string `json:"tensile_strength"`
	YieldStrength   string `json:"yield_strength"`
	Elongation      string `json:"elongation"`
	ReductionOfArea string `json:"reduction_of_area"`
	ImpactStrength  string `json:"impact_strength"`
	HeatTreatment   string `json:"heat_treatment"`
}

type PhysicalProps struct {
	Temperature          string `json:"temperature"`
	ElasticModulus       string `json:"elastic_modulus"`
	ThermalExpansion     string `json:"thermal_expansion"`
	ThermalConductivity  string `json:"thermal_conductivity"`
	Density              string `json:"density"`
	SpecificHeat         string `json:"specific_heat"`
	ElectricalResistance string `json:"electrical_resistance"`
}

type HardnessRecord struct {
	Condition string `json:"condition"`
	Value     string `json:"value"`
}

type OperatingLimits struct {
	Load        string `json:"load"`
	Speed       string `json:"speed"`
	LoadSpeed   string `json:"load_speed"`
	Temperature string `json:"temperature"`
}

