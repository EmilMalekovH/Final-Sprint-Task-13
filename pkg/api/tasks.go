package api

import (
	"net/http"

	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/db"
)

const tasksLimit = 50

// TasksResp описывает ответ со списком задач.
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler возвращает список ближайших задач.
// При наличии параметра search выполняется поиск по тексту или дате.
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]string{
			"error": "метод не поддерживается",
		})
		return
	}

	search := r.FormValue("search")

	tasks, err := db.SearchTasks(tasksLimit, search)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
