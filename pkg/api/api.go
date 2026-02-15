// здесь регистрируем обработчики
package api

import (
	"net/http"
	"time"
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
	// обработка других методов будет добавлена на следующих шагах
	case http.MethodPost:
		addTaskHandler(w, r)
	}
}
