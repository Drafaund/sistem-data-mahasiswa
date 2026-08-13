package store

import (
	"database/sql"

	"app1backend/internal/models"
)

type JurusanStore struct {
	DB *sql.DB
}

func NewJurusanStore(db *sql.DB) *JurusanStore {
	return &JurusanStore{DB: db}
}

func (s *JurusanStore) List() ([]models.Jurusan, error) {
	rows, err := s.DB.Query(`
		SELECT id_jurusan, nama_jurusan, fakultas, jenjang
		FROM jurusan
		ORDER BY nama_jurusan
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.Jurusan{}
	for rows.Next() {
		var j models.Jurusan
		if err := rows.Scan(&j.IDJurusan, &j.NamaJurusan, &j.Fakultas, &j.Jenjang); err != nil {
			return nil, err
		}
		result = append(result, j)
	}
	return result, rows.Err()
}
