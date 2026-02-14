package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

// здесь разместится функция addTaskHandler()
func addTaskHandler(w http.ResponseWriter, r *http.Request) {

	// 1 Нужно десериализовать полученный в запросе JSON в переменную var task db.Task
	var task db.Task

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 2 Проверить, что поле task.Title не пустое
	if task.Title == "" {
		writeError(w, "title empty", http.StatusBadRequest)
		return
	}

	// 3 Проверить на корректность полученное значение task.Date.
	if err := checkDate(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 4 Пришла очередь вызвать функцию db.AddTask(task), чтобы добавить задачу в базу данных.
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]int64{"id": id})
}

// 3 Проверить на корректность полученное значение task.Date.
// Это лучше сделать в отдельной функции checkDate(task *db.Task) error
func checkDate(task *db.Task) error {

	// если сегодня (now) больше task.Date (t)
	now := time.Now()
	var next string

	// если task.Date пустая строка, то присваиваем ему текущее время
	if task.Date == "" {
		task.Date = now.Format(tlayout)
	}

	// проверяем, что в task.Date указана корректная дата
	t, err := time.Parse(tlayout, task.Date)
	if err != nil {
		return err
	}

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	// если сегодня (now) больше task.Date (t)
	if afterNow(now, t) {
		if task.Repeat == "" {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(tlayout)
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	return nil
}

// 5 Осталось возвратить идентификатор добавленной задачи в виде JSON.
// Так как обработчики API запросов возвращают данные в формате JSON,
// то имеет смысл реализовать отдельную функцию, например, writeJson(w http.ResponseWriter, data any),
// которая будет сериализовать data в JSON.

func writeJson(w http.ResponseWriter, data any) {
	// сериализуем данные
	resp, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// в заголовок записываем тип контента, у нас это данные в формате JSON
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	// так как все успешно, то статус OK
	w.WriteHeader(http.StatusOK)
	// записываем сериализованные в JSON данные в тело ответа
	w.Write(resp)
}

// вспомогательная функция, пишущая ошибки
func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
	})
}
