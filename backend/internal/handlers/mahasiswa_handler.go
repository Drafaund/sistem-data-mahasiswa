package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/lib/pq"

	"app1backend/internal/models"
	"app1backend/internal/store"
	"app1backend/internal/validation"
)

type MahasiswaHandler struct {
	Store *store.MahasiswaStore
}

func NewMahasiswaHandler(s *store.MahasiswaStore) *MahasiswaHandler {
	return &MahasiswaHandler{Store: s}
}

// List godoc
// GET /api/mahasiswa?search=
func (h *MahasiswaHandler) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	data, err := h.Store.List(search)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal mengambil data mahasiswa")
		return
	}
	writeJSON(w, http.StatusOK, data)
}

// GET /api/mahasiswa/{id}
func (h *MahasiswaHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}

	data, err := h.Store.GetByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal mengambil data mahasiswa")
		return
	}
	if data == nil {
		writeError(w, http.StatusNotFound, "mahasiswa tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, data)
}

// POST /api/mahasiswa
func (h *MahasiswaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var m models.Mahasiswa
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeError(w, http.StatusBadRequest, "body request tidak valid")
		return
	}

	if errs := validation.ValidateMahasiswa(m); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, models.ErrorResponse{Errors: errs})
		return
	}

	id, err := h.Store.Create(m)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "NIM sudah terdaftar")
			return
		}
		writeError(w, http.StatusInternalServerError, "gagal menyimpan data mahasiswa")
		return
	}

	m.ID = id
	writeJSON(w, http.StatusCreated, m)
}

// PUT /api/mahasiswa/{id}
func (h *MahasiswaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}

	var m models.Mahasiswa
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeError(w, http.StatusBadRequest, "body request tidak valid")
		return
	}

	if errs := validation.ValidateMahasiswa(m); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, models.ErrorResponse{Errors: errs})
		return
	}

	if err := h.Store.Update(id, m); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "mahasiswa tidak ditemukan")
			return
		}
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "NIM sudah terdaftar")
			return
		}
		writeError(w, http.StatusInternalServerError, "gagal memperbarui data mahasiswa")
		return
	}

	m.ID = id
	writeJSON(w, http.StatusOK, m)
}

// DELETE /api/mahasiswa/{id}
func (h *MahasiswaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}

	if err := h.Store.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "mahasiswa tidak ditemukan")
			return
		}
		writeError(w, http.StatusInternalServerError, "gagal menghapus data mahasiswa")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}
