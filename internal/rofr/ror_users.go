package rofr

import (
	"fmt"
	"stratmastergodb/internal/maincontext"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Функция для хеширования пароля
func HashPassword(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("ошибка при хешировании пароля: %w", err)
	}
	return hash, nil
}

// Функция для проверки пароля
func CheckPassword(hash []byte, password string) bool {
	err := bcrypt.CompareHashAndPassword(hash, []byte(password))
	return err == nil
}

func SaveUser(ctx *maincontext.MainContext, name, object, password string) {

	log := ctx.GetLogger()

	passwordHas, err := HashPassword(password)
	if err != nil {
		log.Error("при сохранении пользователя", "", err)
	}
	db := ctx.GetDB()
	query := `INSERT INTO info.users_ror (user_name,"password",object_name) VALUES ($1,$2,$3)`
	_, err = db.Exec(query,
		name,
		passwordHas,
		object,
	)
	// if err != nil {
	// 	log.Error("при сохранении пользователя", "", err)
	// }
	var sd error
	if err != nil {
		// var pqerr *pq.Error
		if pqerr, ok := err.(*pq.Error); ok && pqerr.Code.Name() == "unique_violation" {
			sd = fmt.Errorf("имя пользователя '%s' уже занято попробуйте другое имя", name)
		}
		log.Info("", "", sd, "", err)
	}

}

func LoginUser(ctx *maincontext.MainContext, name, password, objsect string) (string, bool) {

	log := ctx.GetLogger()

	db := ctx.GetDB()

	query := `SELECT ur.* FROM info.users_ror AS ur where ur.user_name = $1 and ur.object_name = $2`
	rows, err := db.Query(query,
		name,
		objsect,
	)
	if err != nil {
		return "Отказанно в доступе", false
	}

	var User UserRor

	for rows.Next() {

		if err := rows.Scan(&User.Name, &User.PasswordHash, &User.Object); err != nil {
			log.Error("Ошибка при чтении данных по пользователям", "error", err)
			return "Отказанно в доступе", false
		}

	}

	if User.Name != "" {
		if CheckPassword(User.PasswordHash, password) {
			return "", true
		} else {
			return "Неверные Логин/Пароль", false
		}
	} else {
		return "Пользователь не найден", false
	}

}

func DeleteUser(ctx *maincontext.MainContext, name string) bool {

	log := ctx.GetLogger()
	db := ctx.GetDB()

	query := `DELETE FROM info.users_ror WHERE user_name=$1`

	sqlResult, err := db.Exec(query, name)

	if err != nil {
		log.Error("при удалении записи о пользователе", "", err)
		return false
	}
	countRow, err := sqlResult.RowsAffected()
	if err != nil {
		log.Error("при удалении записи о пользователе", "", err)
		return false
	}
	if countRow == 0 {
		return false
	}
	return true
}
