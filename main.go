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
	if err := db.Init("scheduler.db"); err != nil {
		panic(err)
	}
	//запуск сервера
	http.Handle("/", http.FileServer(http.Dir("./web")))
	if err := http.ListenAndServe(":7540", nil); err != nil {
		panic(err)
	}
}
