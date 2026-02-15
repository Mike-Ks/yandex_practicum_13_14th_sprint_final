package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Чтобы работать с задачей, нужно где-то хранить её параметры.
// Создайте структуру Task с нужными полями.
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date,omitempty"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat,omitempty"`
}

// написать функцию AddTask(task *Task) (int64, error), которая будет
// добавлять задачу в таблицу scheduler и возвращает идентификатор добавленной записи.
func AddTask(task *Task) (int64, error) {
	var id int64
	// определите запрос
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

// основная логика получения записей из базы данных
func Tasks(limit int) ([]*Task, error) {

	tasks := []*Task{}

	rows, err := db.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		task := Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

// функция по указанному id должна возвращать структуру или указатель на структуру Task
func GetTask(id string) (*Task, error) {
	task := Task{}

	row := db.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id)
	err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf(`no row matches`)
	}
	if err != nil {
		return nil, fmt.Errorf("GetTask: %w", err)
	}
	return &task, nil
}

// функция для сохранения результатов редактирования
func UpdateTask(task *Task) error {

	query := `UPDATE scheduler SET date=?, title=?, comment=?, repeat=? WHERE id=?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	// метод RowsAffected() возвращает количество записей к которым
	// был применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

// функция удаления task по указанному id
func DeleteTask(id string) error {

	res, err := db.Exec(`DELETE FROM scheduler WHERE id=?`, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// функция для обновления даты повторяющегося события
func UpdateDate(next string, id string) error {

	res, err := db.Exec(`UPDATE scheduler SET date=? WHERE id=?`, next, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`task not found`)
	}
	return nil
}
