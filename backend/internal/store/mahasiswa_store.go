package store

import (
	"database/sql"
	"strings"
	"time"

	"app1backend/internal/models"
)

type MahasiswaStore struct {
	DB *sql.DB
}

func NewMahasiswaStore(db *sql.DB) *MahasiswaStore {
	return &MahasiswaStore{DB: db}
}

const baseSelect = `
	SELECT m.id, m.nama, m.umur, m.nim, m.tgl_lahir, m.alamat, m.id_jurusan,
	       j.nama_jurusan, j.fakultas, j.jenjang
	FROM mahasiswa m
	JOIN jurusan j ON j.id_jurusan = m.id_jurusan
`

// List mengambil semua mahasiswa, opsional difilter dengan search
// (cocok di nama ATAU nim, case-insensitive).
func (s *MahasiswaStore) List(search string) ([]models.MahasiswaDetail, error) {
	query := baseSelect
	args := []interface{}{}

	if strings.TrimSpace(search) != "" {
		query += " WHERE m.nama ILIKE $1 OR m.nim ILIKE $1 "
		args = append(args, "%"+search+"%")
	}
	query += " ORDER BY m.id DESC"

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.MahasiswaDetail{}
	for rows.Next() {
		m, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

func (s *MahasiswaStore) GetByID(id int) (*models.MahasiswaDetail, error) {
	query := baseSelect + " WHERE m.id = $1"

	var m models.MahasiswaDetail
	var tglLahir time.Time

	err := s.DB.QueryRow(query, id).Scan(
		&m.ID, &m.Nama, &m.Umur, &m.NIM, &tglLahir, &m.Alamat, &m.IDJurusan,
		&m.NamaJurusan, &m.Fakultas, &m.Jenjang,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m.TglLahir = tglLahir.Format("2006-01-02")
	return &m, nil
}

func (s *MahasiswaStore) Create(m models.Mahasiswa) (int, error) {
	var id int
	query := `
		INSERT INTO mahasiswa (nama, umur, nim, tgl_lahir, alamat, id_jurusan)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	err := s.DB.QueryRow(query, m.Nama, m.Umur, m.NIM, m.TglLahir, m.Alamat, m.IDJurusan).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *MahasiswaStore) Update(id int, m models.Mahasiswa) error {
	query := `
		UPDATE mahasiswa
		SET nama = $1, umur = $2, nim = $3, tgl_lahir = $4, alamat = $5, id_jurusan = $6
		WHERE id = $7
	`
	res, err := s.DB.Exec(query, m.Nama, m.Umur, m.NIM, m.TglLahir, m.Alamat, m.IDJurusan, id)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *MahasiswaStore) Delete(id int) error {
	res, err := s.DB.Exec("DELETE FROM mahasiswa WHERE id = $1", id)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// scanRow adalah helper kecil supaya List() tidak duplikasi kode scan.
func scanRow(rows *sql.Rows) (models.MahasiswaDetail, error) {
	var m models.MahasiswaDetail
	var tglLahir time.Time

	err := rows.Scan(
		&m.ID, &m.Nama, &m.Umur, &m.NIM, &tglLahir, &m.Alamat, &m.IDJurusan,
		&m.NamaJurusan, &m.Fakultas, &m.Jenjang,
	)
	if err != nil {
		return m, err
	}
	m.TglLahir = tglLahir.Format("2006-01-02")
	return m, nil
}
