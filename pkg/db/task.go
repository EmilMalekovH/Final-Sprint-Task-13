package db

import (
	"fmt"
	"strings"
	"time"
)

// Task описывает задачу, хранящуюся в таблице scheduler.
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет новую задачу в базу данных
// и возвращает идентификатор созданной записи.
func AddTask(task *Task) (int64, error) {
	query := `
		INSERT INTO scheduler (date, title, comment, repeat)
		VALUES (?, ?, ?, ?)
	`

	res, err := db.Exec(
		query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

// GetTask возвращает задачу по её идентификатору.
func GetTask(id string) (*Task, error) {
	task := new(Task)

	query := `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE id = ?
	`

	err := db.QueryRow(query, id).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// UpdateTask обновляет существующую задачу.
func UpdateTask(task *Task) error {
	query := `
		UPDATE scheduler
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?
	`

	res, err := db.Exec(
		query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача с id %s не найдена", task.ID)
	}

	return nil
}

// Tasks возвращает ближайшие задачи, отсортированные по дате.
func Tasks(limit int) ([]*Task, error) {
	query := `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		ORDER BY date, id
		LIMIT ?
	`

	return selectTasks(query, limit)
}

// SearchTasks возвращает задачи, подходящие под поисковый запрос.
// Если запрос является датой формата 02.01.2006, поиск выполняется по дате.
func SearchTasks(limit int, search string) ([]*Task, error) {
	search = strings.TrimSpace(search)

	if search == "" {
		return Tasks(limit)
	}

	if date, err := time.Parse("02.01.2006", search); err == nil {
		query := `
			SELECT id, date, title, comment, repeat
			FROM scheduler
			WHERE date = ?
			ORDER BY date, id
			LIMIT ?
		`

		return selectTasks(query, date.Format("20060102"), limit)
	}

	query := `
		SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE title LIKE ? OR comment LIKE ?
		ORDER BY date, id
		LIMIT ?
	`

	pattern := "%" + search + "%"
	return selectTasks(query, pattern, pattern, limit)
}

// selectTasks выполняет SELECT-запрос и преобразует результат в список задач.
func selectTasks(query string, args ...any) ([]*Task, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {
		task := new(Task)

		err = rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// DeleteTask удаляет задачу по её идентификатору.
func DeleteTask(id string) error {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача с id %s не найдена", id)
	}

	return nil
}

// UpdateDate изменяет дату следующего выполнения задачи.
func UpdateDate(next string, id string) error {
	res, err := db.Exec(
		`UPDATE scheduler SET date = ? WHERE id = ?`,
		next,
		id,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача с id %s не найдена", id)
	}

	return nil
}
