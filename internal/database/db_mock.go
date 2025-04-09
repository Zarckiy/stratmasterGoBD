package db

import (
	"database/sql"
	"errors"
)

// MockDatabase - структура для тестирования (имитация базы данных)
type MockDatabase struct {
	QueryFunc func(query string, args ...interface{}) (*sql.Rows, error)
	ExecFunc  func(query string, args ...interface{}) (sql.Result, error)
	CloseFunc func() error
}

func (m *MockDatabase) Query(query string, args ...interface{}) (*sql.Rows, error) {
	if m.QueryFunc != nil {
		return m.QueryFunc(query, args...)
	}
	return nil, errors.New("Query not implemented")
}

func (m *MockDatabase) Exec(query string, args ...interface{}) (sql.Result, error) {
	if m.ExecFunc != nil {
		return m.ExecFunc(query, args...)
	}
	return nil, errors.New("Exec not implemented")
}

func (m *MockDatabase) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return errors.New("Close not implemented")
}
