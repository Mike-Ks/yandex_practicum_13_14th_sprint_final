package api

import (
	"net/http"

	"github.com/Mike-Ks/yandex_practicum_13_14th_sprint_final/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	// проверка метода
	if r.Method != http.MethodGet {
		writeError(w, "method GET expected", http.StatusBadRequest)
		return
	}

	tasks, err := db.Tasks(50) // в параметре максимальное количество записей
	if err != nil {
		// здесь вызываете функцию, которая возвращает ошибку в JSON
		// её желательно было реализовать на предыдущем шаге
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// следите за результирующим слайсом. Если он равен nil, нужно создавать пустой слайс
	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
