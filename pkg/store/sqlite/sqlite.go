package sqliteStore

import (
	"database/sql"
	"fmt"
	"time"
	"todoapp/pkg/types"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	db *sql.DB
}

func New() (*Store, error) {
	// DSN с таймаутом 5 секунд
	// _busy_timeout=5000 значит: если база заблокирована, ждем до 5 секунд
	//dsn := "file:./sqlite-database.db?_busy_timeout=5000&_journal_mode=WAL"

	db, err := sql.Open("sqlite3", "./sqlite-database.db")

	if err != nil {
		return nil, err
	}
	s := Store{
		db: db,
	}
	return &s, nil
}

func (s Store) CreateTable() error {
	createTableSQL := `CREATE TABLE IF NOT EXISTS tasks (
        "ID" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
        "Description" TEXT,
        "CreatedAt" TEXT ,
		"DueDate" TEXT,
        "Completed" BOOLEAN
      );`

	statement, err := s.db.Prepare(createTableSQL)
	if err != nil {
		return fmt.Errorf("failed to prepare table creation statement: %v", err)
	}

	statement.Exec()
	return nil
}

func (s Store) Close() error {
	return s.db.Close()
}

func (s Store) AddTask(description string, dueDate *time.Time) error {
	var dueStr interface{}
	if dueDate != nil {
		dueStr = dueDate.Format(time.RFC3339)
	} else {
		dueStr = nil // store NULL in SQLite
	}
	_, err := s.db.Exec("INSERT INTO tasks (description, createdAt, duedate, completed) VALUES (?, ?, ?, ?)", description, time.Now().Format(time.RFC3339), dueStr, false)
	return err
}

func (s Store) MarkComplete(taskId int) error {
	_, err := s.db.Exec("UPDATE tasks SET completed = ? WHERE id = ?", true, taskId)
	return err
}

func (s Store) DeleteTask(taskId int) error {
	_, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", taskId)
	return err
}

func (s Store) ListTasks() ([]types.Task, error) {
	rows, err := s.db.Query("SELECT id, description, createdAt, DueDate, completed FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []types.Task
	for rows.Next() {
		var task types.Task
		var createdAtStr string
		var dueStr sql.NullString

		if err := rows.Scan(&task.ID, &task.Description, &createdAtStr, &dueStr, &task.Completed); err != nil {
			return nil, fmt.Errorf("failed to scan row: %v", err)
		}

		task.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse CreatedAt: %v", err)
		}
		if dueStr.Valid {
			t, _ := time.Parse(time.RFC3339, dueStr.String)
			task.DueDate = &t
		} else {
			task.DueDate = nil
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}
	return tasks, nil
}

func (s Store) Clear() error {
	_, err := s.db.Exec("DROP TABLE IF EXISTS tasks")
	return err
}
