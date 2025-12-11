package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"metal-grades-parser/internal/models"

	_ "modernc.org/sqlite"
)

// Re-export models types для удобства
type MaterialGroup = models.MaterialGroup
type Material = models.Material
type Grade = models.Grade

// SQLiteStorage - хранилище на базе SQLite
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage создает новое SQLite хранилище
func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	s := &SQLiteStorage{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return s, nil
}

// initSchema создает таблицы
func (s *SQLiteStorage) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS material_groups (
		id INTEGER PRIMARY KEY,
		title TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS materials (
		id INTEGER PRIMARY KEY,
		title TEXT NOT NULL,
		material_group_id INTEGER NOT NULL,
		FOREIGN KEY (material_group_id) REFERENCES material_groups(id)
	);

	CREATE TABLE IF NOT EXISTS grades (
		id INTEGER PRIMARY KEY,
		title TEXT NOT NULL,
		material_id INTEGER NOT NULL,
		FOREIGN KEY (material_id) REFERENCES materials(id)
	);

	CREATE TABLE IF NOT EXISTS grade_details (
		grade_id INTEGER PRIMARY KEY,
		grade_title TEXT NOT NULL,
		classification TEXT,
		application TEXT,
		chemical_composition TEXT, -- JSON
		mechanical_properties TEXT, -- JSON
		physical_properties TEXT,   -- JSON
		hardness TEXT,              -- JSON
		operating_limits TEXT,      -- JSON
		raw_html TEXT,
		parsed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (grade_id) REFERENCES grades(id)
	);

	CREATE INDEX IF NOT EXISTS idx_materials_group ON materials(material_group_id);
	CREATE INDEX IF NOT EXISTS idx_grades_material ON grades(material_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

// SaveMaterialGroups сохраняет группы материалов
func (s *SQLiteStorage) SaveMaterialGroups(groups []models.MaterialGroup) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT OR REPLACE INTO material_groups (id, title) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, g := range groups {
		if _, err := stmt.Exec(g.ID, g.Title); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SaveMaterials сохраняет материалы
func (s *SQLiteStorage) SaveMaterials(materials []models.Material) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT OR REPLACE INTO materials (id, title, material_group_id) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, m := range materials {
		if _, err := stmt.Exec(m.ID, m.Title, m.MaterialGroupID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SaveGrades сохраняет марки
func (s *SQLiteStorage) SaveGrades(grades []models.Grade) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT OR REPLACE INTO grades (id, title, material_id) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, g := range grades {
		if _, err := stmt.Exec(g.ID, g.Title, g.MaterialID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SaveGradeDetails сохраняет детальную информацию о марке
func (s *SQLiteStorage) SaveGradeDetails(details *GradeDetails) error {
	chemJSON, _ := json.Marshal(details.ChemicalComposition)
	mechJSON, _ := json.Marshal(details.MechanicalProperties)
	physJSON, _ := json.Marshal(details.PhysicalProperties)
	hardJSON, _ := json.Marshal(details.Hardness)
	limitsJSON, _ := json.Marshal(details.OperatingLimits)

	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO grade_details 
		(grade_id, grade_title, classification, application, 
		 chemical_composition, mechanical_properties, physical_properties, 
		 hardness, operating_limits, raw_html, parsed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		details.GradeID, details.GradeTitle, details.Classification, details.Application,
		string(chemJSON), string(mechJSON), string(physJSON),
		string(hardJSON), string(limitsJSON), details.RawHTML)

	return err
}

// GetAllGrades возвращает все марки с информацией о группе и материале
func (s *SQLiteStorage) GetAllGrades() ([]GradeWithPath, error) {
	rows, err := s.db.Query(`
		SELECT g.id, g.title, g.material_id, m.title, m.material_group_id, mg.title
		FROM grades g
		JOIN materials m ON g.material_id = m.id
		JOIN material_groups mg ON m.material_group_id = mg.id
		ORDER BY mg.title, m.title, g.title
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grades []GradeWithPath
	for rows.Next() {
		var g GradeWithPath
		if err := rows.Scan(&g.GradeID, &g.GradeTitle, &g.MaterialID, &g.MaterialTitle,
			&g.GroupID, &g.GroupTitle); err != nil {
			return nil, err
		}
		grades = append(grades, g)
	}

	return grades, rows.Err()
}

// GetUnparsedGrades возвращает марки без детальной информации
func (s *SQLiteStorage) GetUnparsedGrades() ([]GradeWithPath, error) {
	rows, err := s.db.Query(`
		SELECT g.id, g.title, g.material_id, m.title, m.material_group_id, mg.title
		FROM grades g
		JOIN materials m ON g.material_id = m.id
		JOIN material_groups mg ON m.material_group_id = mg.id
		LEFT JOIN grade_details gd ON g.id = gd.grade_id
		WHERE gd.grade_id IS NULL
		ORDER BY mg.title, m.title, g.title
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grades []GradeWithPath
	for rows.Next() {
		var g GradeWithPath
		if err := rows.Scan(&g.GradeID, &g.GradeTitle, &g.MaterialID, &g.MaterialTitle,
			&g.GroupID, &g.GroupTitle); err != nil {
			return nil, err
		}
		grades = append(grades, g)
	}

	return grades, rows.Err()
}

// GetGradeDetails возвращает детальную информацию о марке
func (s *SQLiteStorage) GetGradeDetails(gradeID int) (*GradeDetails, error) {
	var details GradeDetails
	var chemJSON, mechJSON, physJSON, hardJSON, limitsJSON string

	err := s.db.QueryRow(`
		SELECT grade_id, grade_title, classification, application,
		       chemical_composition, mechanical_properties, physical_properties,
		       hardness, operating_limits, raw_html
		FROM grade_details WHERE grade_id = ?`, gradeID).Scan(
		&details.GradeID, &details.GradeTitle, &details.Classification, &details.Application,
		&chemJSON, &mechJSON, &physJSON, &hardJSON, &limitsJSON, &details.RawHTML)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(chemJSON), &details.ChemicalComposition)
	json.Unmarshal([]byte(mechJSON), &details.MechanicalProperties)
	json.Unmarshal([]byte(physJSON), &details.PhysicalProperties)
	json.Unmarshal([]byte(hardJSON), &details.Hardness)
	json.Unmarshal([]byte(limitsJSON), &details.OperatingLimits)

	return &details, nil
}

// GetStats возвращает статистику
func (s *SQLiteStorage) GetStats() (total, parsed int, err error) {
	err = s.db.QueryRow("SELECT COUNT(*) FROM grades").Scan(&total)
	if err != nil {
		return
	}
	err = s.db.QueryRow("SELECT COUNT(*) FROM grade_details").Scan(&parsed)
	return
}

// Close закрывает соединение с БД
func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

