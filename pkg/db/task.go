package db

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
