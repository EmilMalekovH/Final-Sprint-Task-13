package api

import (
	"net/http"

	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/db"
)

// deleteTaskHandler удаляет задачу по её идентификатору.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "не указан идентификатор задачи",
		})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, map[string]string{})
}
