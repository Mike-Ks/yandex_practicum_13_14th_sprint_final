package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {

	// десериализация полученного в запросе JSON в переменную var task db.Task
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// проверка, что поле task.Title не пустое
	if task.Title == "" {
		writeError(w, "title empty", http.StatusBadRequest)
		return
	}

	// проверка на корректность полученного значения task.Date.
	if err := checkDate(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// вызов функции db.AddTask(task), чтобы добавить задачу в базу данных.
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]int64{"id": id})
}

// проверка  полученного значения task.Date на корректность в отдельной функции
func checkDate(task *db.Task) error {

	// если сегодня (now) больше task.Date (t)
	now := time.Now()
	var next string

	// если task.Date пустая строка, то присваиваем ему текущее время
	if task.Date == "" {
		task.Date = now.Format(Tlayout)
	}

	// проверяем, что в task.Date указана корректная дата
	t, err := time.Parse(Tlayout, task.Date)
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
			task.Date = now.Format(Tlayout)
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	return nil
}

// функция сериализует data в JSON.
func writeJson(w http.ResponseWriter, data any) {
	// сериализуем данные
	resp, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// запись в заголовок типа контента, у нас это данные в формате JSON
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	// так как все успешно, то статус OK
	w.WriteHeader(http.StatusOK)
	// запись сериализованных в JSON данных в тело ответа
	w.Write(resp)
}

// вспомогательная функция, пишущая ошибки
func writeError(w http.ResponseWriter, msg string, code int) {
	// кодирование заранее, на случай, если надо будет отправить HTTP-статус ошибки
	payload, err := json.Marshal(map[string]string{"error": msg})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(payload)
}
