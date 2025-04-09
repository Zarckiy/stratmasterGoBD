package db

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSQLDatabase(t *testing.T) {
	// Тест реального подключения к базе данных
	// Пропускается, если нет доступа к реальной БД
	t.Skip("Пропуск тестов с реальной базой данных")
}

func TestMockDatabase(t *testing.T) {
	// Создаем моковую базу данных
	mockDB := &MockDatabase{
		QueryFunc: func(query string, args ...interface{}) (*sql.Rows, error) {
			if query == "SELECT * FROM users WHERE id = ?" && args[0] == 1 {
				return nil, nil // Возвращаем пустой результат
			}
			return nil, errors.New("Query error")
		},
		ExecFunc: func(query string, args ...interface{}) (sql.Result, error) {
			if query == "INSERT INTO users (name) VALUES (?)" && args[0] == "John" {
				return nil, nil // Возвращаем успешное выполнение
			}
			return nil, errors.New("Exec error")
		},
		CloseFunc: func() error {
			return nil // Закрытие без ошибок
		},
	}

	// Тест Query
	_, err := mockDB.Query("SELECT * FROM users WHERE id = ?", 1)
	if err != nil {
		t.Errorf("Query failed: %v", err)
	}

	// Тест Exec
	_, err = mockDB.Exec("INSERT INTO users (name) VALUES (?)", "John")
	if err != nil {
		t.Errorf("Exec failed: %v", err)
	}

	// Тест Close
	err = mockDB.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}
