package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"

	"app1backend/internal/config"
)

// Connect membuka koneksi ke Postgres dengan retry, karena saat jalan
// lewat docker-compose, container backend seringkali start lebih cepat
// daripada postgres siap menerima koneksi.
func Connect(cfg config.Config) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	var conn *sql.DB
	var err error

	for attempt := 1; attempt <= 10; attempt++ {
		conn, err = sql.Open("postgres", dsn)
		if err == nil {
			err = conn.Ping()
		}
		if err == nil {
			log.Println("database connected")
			return conn
		}
		log.Printf("database belum siap, retry %d/10 dalam 2 detik...", attempt)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("gagal konek ke database setelah beberapa kali percobaan: %v", err)
	return nil
}
