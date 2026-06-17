package api

import (
	"net/http"
	"strings"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	search := strings.TrimSpace(r.FormValue("search"))

	var (
		tasks []*db.Task
		err   error
	)
	if search == "" {
		tasks, err = db.Tasks(50)
	} else {
		tasks, err = db.SearchTasks(search, 50)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
