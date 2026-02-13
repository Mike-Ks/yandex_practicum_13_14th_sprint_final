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
}

func nextDayHandler(w http.ResponseWriter, req *http.Request) {

	// Чтобы получить значения GET-параметров now, date, repeat,
	// в обработчике можно использовать метод FormValue
	nowStr := req.FormValue("now")
	date := req.FormValue("date")
	repeat := req.FormValue("repeat")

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
