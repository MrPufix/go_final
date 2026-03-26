package api

import (
	"net/http"
	"time"

	"github.com/MrPufix/go_final/pkg/db"
)

const SearchDateFormat = "02.01.2006"

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")

	date, err := time.Parse(SearchDateFormat, search)
	isDateSearch := false
	if err == nil {
		isDateSearch = true
		search = date.Format(DateFormat)
	}

	tasks, err := db.Tasks(50, search, isDateSearch)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJSON(w, TasksResp{Tasks: tasks}, http.StatusOK)
}
