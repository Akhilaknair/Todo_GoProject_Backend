package dbHelper

import (
	"Todo/db"
	"Todo/model"
	"database/sql"
	"errors"
	"time"
)

func CreateTodo(body model.TodoRequest) error {
	query := `insert into todos (title, description, deadline,user_id) 
               values (trim($1), trim($2), $3, $4)`

	_, err := db.Todo.Exec(query, body.Title, body.Description, body.Deadline, body.UserID)
	return err
}

func GetAllTodos(userID, status string, selectedDate *time.Time) ([]model.Todo, error) {
	query := `SELECT todo_id, title, description, status, deadline, created_at
				FROM todos
				WHERE user_id = $1
				  AND archived_at IS NULL
				  AND (
						$2 = ''
						OR status = $2::todo_status
					  )
				  AND (
						$3::timestamp IS NULL OR deadline <= $3::timestamp
					  )
				  order by created_at desc;`

	args := []interface{}{userID, status, selectedDate}

	todos := make([]model.Todo, 0)
	err := db.Todo.Select(&todos, query, args...)
	return todos, err
}

func DeleteAllTodos(userID string) error {
	query := `update todos
              set archived_at = now()
              where user_id = $1
              and archived_at is null`

	_, err := db.Todo.Exec(query, userID)
	return err
}

func IsTodoExists(title, userID string) (bool, error) {
	query := `select count(todo_id)>0 as is_exist
            from todos 
            where lower(title)=lower($1) 
            and user_id=$2
            and archived_at is null`

	var check bool
	err := db.Todo.Get(&check, query, title, userID)
	return check, err
}

func UpdateTodoStatus(userID, todoID string) error {
	query := `update todos
              set status = 'complete',
              updated_at = now()
              where todo_id = $1
              and user_id = $2
              and archived_at is null`

	_, err := db.Todo.Exec(query, todoID, userID)
	return err
}

func DeleteTodo(userID, todoID string) error {
	query := `update todos 
              set archived_at = now()
              where user_id = $1
              and todo_id = $2
              and archived_at is null`

	_, err := db.Todo.Exec(query, userID, todoID)
	return err
}

func GetTodoByID(todoID, userID string) (*model.Todo, error) {
	query := `SELECT todo_id, title, description, status, deadline, created_at
				FROM todos
				WHERE todo_id = $1
				AND user_id = $2`

	var todo model.Todo
	err := db.Todo.Get(&todo, query, todoID, userID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("todo not found")
	}
	if err != nil {
		return nil, err
	}

	return &todo, nil
}
