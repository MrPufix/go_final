package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

type RepeatRule struct {
	Name string
	Args []string
}

type RepeatHandler func(now time.Time, date time.Time, args []string) (string, error)

var handlers = map[string]RepeatHandler{
	"d": handleDaily,
	"y": handleYearly,
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	rule, err := parseRepeat(repeat)
	if err != nil {
		return "", err
	}

	handler, ok := handlers[rule.Name]
	if !ok {
		return "", fmt.Errorf("unsupported repeat rule: %s", rule.Name)
	}
	return handler(now, date, rule.Args)
}

func parseRepeat(repeat string) (RepeatRule, error) {
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return RepeatRule{}, fmt.Errorf("empty repeat rule")
	}
	return RepeatRule{
		Name: parts[0],
		Args: parts[1:],
	}, nil
}

func handleDaily(now time.Time, date time.Time, args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("invalid amount of argumens (daily rule requires one argument)")
	}

	days, err := strconv.Atoi(args[0])
	if err != nil || days < 1 || days > 400 {
		return "", fmt.Errorf("invalid daily interval: %s", args[0])
	}

	for {
		date = date.AddDate(0, 0, days)
		if afterNow(date, now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func handleYearly(now time.Time, date time.Time, args []string) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dstart := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now := time.Now()
	if nowStr != "" {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now format", http.StatusBadRequest)
			return
		}
	}

	result, err := NextDate(now, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(result))
}
