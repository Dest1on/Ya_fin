package api

import (
	"net/http"
	"strings"

	"go_final_project/pkg/db"
)

const tasksLimit = 50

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
		tasks, err = db.Tasks(tasksLimit)
	} else {
		tasks, err = db.SearchTasks(search, tasksLimit)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
