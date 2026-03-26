package db

import (
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func GetTask(id string) (*Task, error) {
	task := Task{}
	row := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id)
	err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	return &task, err
}

func UpdateTask(task *Task) (bool, error) {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return false, err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return count > 0, nil

}

func DeleteTask(id string) (bool, error) {
	res, err := DB.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rowsAffected > 0, nil
}

func Tasks(limit int, search string, isDateSearch bool) ([]*Task, error) {
	var tasks []*Task = []*Task{}

	querySearch := ""
	queryArgs := []any{}
	if search != "" {
		fmt.Printf("searching: %s, %v\n", search, isDateSearch)
		if isDateSearch {
			querySearch = "WHERE date = ?"
			queryArgs = append(queryArgs, search)
		} else {
			querySearch = "WHERE title LIKE ? OR comment LIKE ?"
			pattern := "%" + search + "%"
			queryArgs = append(queryArgs, pattern, pattern)
		}
	}
	queryArgs = append(queryArgs, limit)

	query := fmt.Sprintf("SELECT * FROM scheduler %s ORDER BY date LIMIT ?", querySearch)

	rows, err := DB.Query(query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task Task

		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
