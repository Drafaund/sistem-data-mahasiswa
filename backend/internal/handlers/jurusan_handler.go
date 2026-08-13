package handlers

import (
	"net/http"

	"app1backend/internal/store"
)

type JurusanHandler struct {
	Store *store.JurusanStore
}

func NewJurusanHandler(s *store.JurusanStore) *JurusanHandler {
	return &JurusanHandler{Store: s}
}

// GET /api/jurusan
func (h *JurusanHandler) List(w http.ResponseWriter, r *http.Request) {
	data, err := h.Store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal mengambil data jurusan")
		return
	}
	writeJSON(w, http.StatusOK, data)
}
