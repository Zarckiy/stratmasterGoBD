package db

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql" // Драйвер MySQL
	_ "github.com/lib/pq"              // Драйвер PostgreSQL
)

// Database - интерфейс для взаимодействия с базой данных
type Database interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
	Exec(query string, args ...interface{}) (sql.Result, error)
	Close() error
}

// SQLDatabase - структура для работы с реальной базой данных
type SQLDatabase struct {
	db *sql.DB
}

func (d *SQLDatabase) Ping() error {
	panic("unimplemented")
}

// NewSQLDatabase - создает новое подключение к базе данных
func NewSQLDatabase(driver, dsn string) (*SQLDatabase, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	return &SQLDatabase{db: db}, nil
}

// Query - выполнение SQL-запроса
func (d *SQLDatabase) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

// Exec - выполнение команды (INSERT, UPDATE, DELETE)
func (d *SQLDatabase) Exec(query string, args ...interface{}) (sql.Result, error) {
	return d.db.Exec(query, args...)
}

// Close - закрытие соединения с базой данных
func (d *SQLDatabase) Close() error {
	return d.db.Close()
}
