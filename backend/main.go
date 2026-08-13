package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"app1backend/internal/config"
	"app1backend/internal/db"
	"app1backend/internal/handlers"
	"app1backend/internal/store"
)

func main() {
	// Load .env untuk dev lokal (go run .). Diabaikan kalau filenya tidak
	// ada — di Docker/production env var sudah di-inject langsung oleh
	// platform, jadi tidak butuh file ini.
	_ = godotenv.Load()

	cfg := config.Load()

	conn := db.Connect(cfg)
	defer conn.Close()

	mahasiswaStore := store.NewMahasiswaStore(conn)
	jurusanStore := store.NewJurusanStore(conn)

	mahasiswaHandler := handlers.NewMahasiswaHandler(mahasiswaStore)
	jurusanHandler := handlers.NewJurusanHandler(jurusanStore)
	exportHandler := handlers.NewExportHandler(mahasiswaStore)

	mux := http.NewServeMux()

	// Rute mahasiswa. Urutan mux.HandleFunc tidak masalah karena Go 1.22+
	// ServeMux sudah bisa cocokkan method + path pattern secara langsung.
	mux.HandleFunc("GET /api/mahasiswa", mahasiswaHandler.List)
	mux.HandleFunc("GET /api/mahasiswa/export", exportHandler.Export)
	mux.HandleFunc("GET /api/mahasiswa/{id}", mahasiswaHandler.Get)
	mux.HandleFunc("POST /api/mahasiswa", mahasiswaHandler.Create)
	mux.HandleFunc("PUT /api/mahasiswa/{id}", mahasiswaHandler.Update)
	mux.HandleFunc("DELETE /api/mahasiswa/{id}", mahasiswaHandler.Delete)

	// Rute jurusan (dipakai buat isi dropdown di frontend).
	mux.HandleFunc("GET /api/jurusan", jurusanHandler.List)

	// Health check, berguna buat docker-compose healthcheck / debugging.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Swagger: serve spec OpenAPI + halaman UI statis yang load Swagger UI
	// dari CDN. Sengaja tidak pakai swag codegen supaya tidak nambah
	// dependency toolchain yang perlu diinstall terpisah.
	mux.HandleFunc("GET /api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})
	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/swagger.html")
	})

	handler := handlers.CORS(mux)

	log.Printf("server jalan di :%s (swagger: http://localhost:%s/swagger/)", cfg.Port, cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
