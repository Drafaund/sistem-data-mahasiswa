package validation

import (
	"strings"
	"time"

	"app1backend/internal/models"
)

// ValidateMahasiswa memvalidasi input mahasiswa di sisi backend.
// Ini validasi yang OTORITATIF - validasi di React cuma buat UX,
// backend tidak boleh percaya begitu saja pada input yang masuk.
func ValidateMahasiswa(m models.Mahasiswa) []models.ValidationError {
	var errs []models.ValidationError

	if strings.TrimSpace(m.Nama) == "" {
		errs = append(errs, models.ValidationError{Field: "nama", Message: "nama wajib diisi"})
	}

	if m.Umur <= 0 || m.Umur >= 100 {
		errs = append(errs, models.ValidationError{Field: "umur", Message: "umur harus antara 1 dan 99"})
	}

	if strings.TrimSpace(m.NIM) == "" {
		errs = append(errs, models.ValidationError{Field: "nim", Message: "NIM wajib diisi"})
	}

	if strings.TrimSpace(m.TglLahir) == "" {
		errs = append(errs, models.ValidationError{Field: "tgl_lahir", Message: "tanggal lahir wajib diisi"})
	} else if _, err := time.Parse("2006-01-02", m.TglLahir); err != nil {
		errs = append(errs, models.ValidationError{Field: "tgl_lahir", Message: "format tanggal harus YYYY-MM-DD"})
	}

	if m.IDJurusan <= 0 {
		errs = append(errs, models.ValidationError{Field: "id_jurusan", Message: "jurusan wajib dipilih dari daftar"})
	}

	return errs
}
