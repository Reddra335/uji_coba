package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	// Format DSN: user:password@tcp(host:port)/nama_database?parseTime=true
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// fallback default, sesuaikan dengan konfigurasi kamu
		dsn = "root:@tcp(127.0.0.1:3306)/fiber_login?parseTime=true"
	}

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Gagal membuka koneksi MySQL:", err)
	}

	// Tes koneksi
	if err = DB.Ping(); err != nil {
		log.Fatal("Gagal ping MySQL:", err)
	}

	log.Println("Database MySQL siap")
}
