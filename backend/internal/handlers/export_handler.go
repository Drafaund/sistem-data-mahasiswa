package handlers

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"

	"app1backend/internal/models"
	"app1backend/internal/store"
)

type ExportHandler struct {
	Store *store.MahasiswaStore
}

func NewExportHandler(s *store.MahasiswaStore) *ExportHandler {
	return &ExportHandler{Store: s}
}

var exportHeaders = []string{
	"ID", "Nama", "Umur", "NIM", "Tanggal Lahir", "Alamat", "Jurusan", "Fakultas", "Jenjang",
}

// GET /api/mahasiswa/export?format=excel|pdf|csv|json&search=
func (h *ExportHandler) Export(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")

	data, err := h.Store.List(r.URL.Query().Get("search"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal mengambil data untuk export")
		return
	}

	switch format {
	case "csv":
		h.exportCSV(w, data)
	case "json":
		h.exportJSON(w, data)
	case "excel":
		h.exportExcel(w, data)
	case "pdf":
		h.exportPDF(w, data)
	default:
		writeError(w, http.StatusBadRequest, "format tidak dikenali, gunakan: excel, pdf, csv, atau json")
	}
}

func toRow(m models.MahasiswaDetail) []string {
	return []string{
		strconv.Itoa(m.ID), m.Nama, strconv.Itoa(m.Umur), m.NIM, m.TglLahir,
		m.Alamat, m.NamaJurusan, m.Fakultas, m.Jenjang,
	}
}

func (h *ExportHandler) exportCSV(w http.ResponseWriter, data []models.MahasiswaDetail) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=mahasiswa.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	_ = writer.Write(exportHeaders)
	for _, m := range data {
		_ = writer.Write(toRow(m))
	}
}

func (h *ExportHandler) exportJSON(w http.ResponseWriter, data []models.MahasiswaDetail) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=mahasiswa.json")
	_ = json.NewEncoder(w).Encode(data)
}

func (h *ExportHandler) exportExcel(w http.ResponseWriter, data []models.MahasiswaDetail) {
	f := excelize.NewFile()
	sheet := "Mahasiswa"
	f.SetSheetName(f.GetSheetName(0), sheet)

	for i, header := range exportHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, header)
	}

	for rowIdx, m := range data {
		row := rowIdx + 2
		values := []interface{}{m.ID, m.Nama, m.Umur, m.NIM, m.TglLahir, m.Alamat, m.NamaJurusan, m.Fakultas, m.Jenjang}
		for colIdx, v := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, row)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=mahasiswa.xlsx")
	if err := f.Write(w); err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat file excel")
	}
}

func (h *ExportHandler) exportPDF(w http.ResponseWriter, data []models.MahasiswaDetail) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.AddPage()

	colWidths := []float64{10, 35, 15, 25, 25, 45, 35, 30, 15}

	pdf.SetFont("Arial", "B", 10)
	for i, header := range exportHeaders {
		pdf.CellFormat(colWidths[i], 8, header, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 9)
	for _, m := range data {
		for i, v := range toRow(m) {
			pdf.CellFormat(colWidths[i], 8, v, "1", 0, "L", false, 0, "")
		}
		pdf.Ln(-1)
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=mahasiswa.pdf")
	if err := pdf.Output(w); err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat file pdf")
	}
}
