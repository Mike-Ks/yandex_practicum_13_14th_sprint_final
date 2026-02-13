package main

import (
	"net/http"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/api"
	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

func main() {
	// Вызывать функцию Init() из server.Run() до запуcка сервера.
	api.Init()

	// вызов БД
	err := db.Init("scheduler.db")

	//запуск сервера
	if err == nil {
		http.Handle("/", http.FileServer(http.Dir("./web")))
		http.ListenAndServe(":7540", nil)
	}
}
