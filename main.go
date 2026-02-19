package main

import (
	"fmt"
	"net/http"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/api"
	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

func main() {
	// вызов функции Init() из server.Run() до запуcка сервера.
	api.Init()

	// вызов БД
	if err := db.Init("scheduler.db"); err != nil {
		panic(err)
	}
	defer db.Close()

	//запуск сервера
	fmt.Printf("Server starting on :7540\n")
	http.Handle("/", http.FileServer(http.Dir("./web")))
	if err := http.ListenAndServe(":7540", nil); err != nil {
		panic(err)
	}
}
