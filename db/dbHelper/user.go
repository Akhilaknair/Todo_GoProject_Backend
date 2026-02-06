package dbHelper

import (
	"Todo/db"
	"Todo/model"
	"Todo/utils"
	"time"
)

func CreateUser(name, email, password string, age int) (string, error) {
	query := `INSERT INTO users (name, email, password, age)
		    	VALUES (trim($1), trim($2), trim($3), $4) returning user_id`

	var userId string
	err := db.Todo.Get(&userId, query, name, email, password, age)
	return userId, err
}

// login
func GetUserID(body model.LoginRequest) (string, error) {
	query := `select user_id,password 
              from users where email=trim($1)
              and archived_at is null `

	var user model.LoginData
	if err := db.Todo.Get(&user, query, body.Email); err != nil {
		return "", err
	}
	if passwordErr := utils.CheckPassword(body.Password, user.PasswordHash); passwordErr != nil {
		return "", passwordErr
	}
	return user.ID, nil
}

func IsUserExists(email string) (bool, error) {
	query := `select count(user_id)>0 as is_exists
                from users
                where email=trim($1) 
                and archived_at is null`

	var check bool
	err := db.Todo.Get(&check, query, email)
	return check, err
}

func CreateSession(userID string) (string, error) {
	var sessionID string
	query := `insert into user_session(user_id) 
             values ($1) returning session_id`

	err := db.Todo.Get(&sessionID, query, userID)
	return sessionID, err
}

func DeleteSession(sessionID string) error {
	query := `update user_session
              set archived_at=now()
              where session_id=$1
              and archived_at is null`

	_, err := db.Todo.Exec(query, sessionID)
	return err
}

//func GetUserIDBySession(sessionID string) (string, error) {
//
//	query := `select user_id
//              from user_session
//              where session_id=$1
//              and archived_at is null`
//
//	var userId string
//	err := db.Todo.Get(&userId, query, sessionID)
//
//	if err != nil {
//		if errors.Is(err, sql.ErrNoRows) {
//			return "", errors.New("invalid session")
//		}
//		return "", err
//	}
//	return userId, err
//
//}

func GetUserById(userID string) (model.User, error) {
	var user model.User
	query := `select user_id,name,email,age 
              from users
              where user_id=$1 
              and archived_at is null`

	err := db.Todo.Get(&user, query, userID)
	return user, err
}

func DeleteUser(userID string) error {
	query := `update users
              set archived_at = now()
              where user_id=$1
              and archived_at is null`

	_, delErr := db.Todo.Exec(query, userID)
	return delErr
}

func GetArchivedAt(sessionID string) (*time.Time, error) {
	var archivedAt *time.Time

	SQL := `SELECT archived_at 
              FROM user_session 
              WHERE session_id = $1`

	getErr := db.Todo.Get(&archivedAt, SQL, sessionID)
	return archivedAt, getErr
}
