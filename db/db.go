package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// OpenMySQL opens a MySQL connection using DSN from env.
// Env: REPLAY_DSN (e.g. "user:pass@tcp(localhost:3306)/dbname?parseTime=true&loc=Asia%2FHo_Chi_Minh")
// If REPLAY_DSN is empty, returns nil, nil (caller can skip replay features).
func OpenMySQL() (*sql.DB, error) {
	dsn := os.Getenv("REPLAY_DSN")
	if dsn == "" {
		return nil, nil
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("mysql ping: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)
	return db, nil
}
