package rofr_test

import (
	"fmt"
	"log/slog"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logger"
	"stratmastergodb/internal/maincontext"
	"stratmastergodb/internal/rofr"
	"testing"
)

// database:
//
//	name: "stratmaster"
//	host: "localhost"
//	port: 5432
//	user: "postgres"
//	password: "Str@t@S@f3ty"
//	driver: "postgres" #postgres или  mysql
type database struct {
	name     string
	host     string
	port     int
	user     string
	password string
	driver   string
}

func setupTestDatabase() (*db.SQLDatabase, error) {

	var cfg = database{
		name:     "stratmaster",
		host:     "localhost",
		port:     5432,
		user:     "postgres",
		password: "Str@t@S@f3ty",
		driver:   "postgres",
	}

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", cfg.host, cfg.port, cfg.user, cfg.password, cfg.name)
	database, err := db.NewSQLDatabase("postgres", dsn)
	if err != nil {
		return nil, err
	}

	return database, nil
}

func setupTestLogger() *slog.Logger {
	err := logger.Init("info", "text", "stdout")
	if err != nil {
		fmt.Println(err)
	}

	log := logger.GetLogger()

	return log
}

func TestSaveUser(t *testing.T) {

	db, err := setupTestDatabase()
	if err != nil {
		fmt.Println(err)
	}

	log := setupTestLogger()

	ctx := maincontext.NewMainContext(nil, nil, log, db)
	tests := []struct {
		testName string
		name     string
		object   string
		password string
	}{
		// TODO: Add test cases.
		{
			testName: "Тест сохранения пользователя",
			name:     "admin",
			object:   "all",
			password: "admin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			rofr.SaveUser(ctx, tt.name, tt.object, tt.password)
		})
	}
}

func TestLoginUser(t *testing.T) {

	db, err := setupTestDatabase()
	if err != nil {
		fmt.Println(err)
	}

	log := setupTestLogger()

	ctx := maincontext.NewMainContext(nil, nil, log, db)

	tests := []struct {
		testName string // description of this test case
		// Named input parameters for target function.
		name     string
		password string
		objsect  string
		want     string
		want2    bool
	}{
		{
			testName: "Тест при правильном пароле",
			name:     "admin",
			password: "admin",
			objsect:  "all",
			want:     "",
			want2:    true,
		},
		{
			testName: "Тест при не верном пароле",
			name:     "admin",
			password: "admin1",
			objsect:  "all",
			want:     "Неверные Логин/Пароль",
			want2:    false,
		},
		{
			testName: "Тест при не верном логине",
			name:     "admin1",
			password: "admin",
			objsect:  "all",
			want:     "Пользователь не найден",
			want2:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := rofr.LoginUser(ctx, tt.name, tt.password, tt.objsect)
			t.Log(tt.testName)
			if got != tt.want {
				t.Errorf("LoginUser() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("LoginUser() = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func TestDeleteUser(t *testing.T) {

	db, err := setupTestDatabase()
	if err != nil {
		fmt.Println(err)
	}

	log := setupTestLogger()

	ctx := maincontext.NewMainContext(nil, nil, log, db)

	rofr.SaveUser(ctx, "testDel", "all", "sss")

	tests := []struct {
		testName string // description of this test case
		// Named input parameters for target function.
		name string
		want bool
	}{
		{
			testName: "Тест с нормальным удалением",
			name:     "testDel",
			want:     true,
		},
		{
			testName: "Тест с попыткой удаления не существующего пользователя",
			name:     "testDelW",
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rofr.DeleteUser(ctx, tt.name)

			if got != tt.want {
				t.Errorf("DeleteUser() = %v, want %v", got, tt.want)
			}
		})
	}
}
