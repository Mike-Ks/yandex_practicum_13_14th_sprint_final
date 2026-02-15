// здесь регистрируем обработчики
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

// функция Init(). В ней будут регистрироваться все обработчики.
// Вызывать её следует из server.Run() до запуcка сервера
// Чтобы получить значения GET-параметров now, date, repeat,
// в обработчике можно использовать метод (r *Request) FormValue(key string) string
// из пакета net/http.
// При этом значение date и repeat вы можете сразу передавать
// в виде строк в функцию NextDate().

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", taskDoneHandler)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	// Чтобы получить значения GET-параметров now, date, repeat,
	// в обработчике можно использовать метод FormValue
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now, err := time.Parse(tlayout, nowStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// значение date и repeat можно сразу передавать в виде строк в функцию NextDate()
	res, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(res))
}

func taskHandler(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	switch r.Method {

	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		putTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeError(w, "method not allowed", 405)
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		writeError(w, "id required", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJson(w, task)
}

func putTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// проверка наличия id
	if task.ID == "" {
		writeError(w, "id required", http.StatusBadRequest)
		return
	}

	// проверка поля task.Title
	if task.Title == "" {
		writeError(w, "title empty", http.StatusBadRequest)
		return
	}

	// проверка на корректность полученного значения task.Date.
	if err := checkDate(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := db.UpdateTask(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJson(w, struct{}{})
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {

	// проверка метода
	if r.Method != http.MethodPost {
		writeError(w, "method POST expected", http.StatusBadRequest)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "id required", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// если задача одноразовая
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJson(w, struct{}{})
		return
	}

	// если задача периодическая
	now := time.Now()

	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	// проверка метода
	if r.Method != http.MethodDelete {
		writeError(w, "method DELETE expected", http.StatusBadRequest)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "id required", http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, struct{}{})
}
