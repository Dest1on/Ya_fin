package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat rule is empty")
	}

	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("repeat rule is empty")
	}

	switch parts[0] {
	case "y":
		if len(parts) != 1 {
			return "", errors.New("invalid yearly repeat rule")
		}
		return nextYearDate(now, start), nil
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid daily repeat rule")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid daily interval")
		}
		return nextDayDate(now, start, interval), nil
	case "w":
		if len(parts) != 2 {
			return "", errors.New("invalid weekly repeat rule")
		}
		weekdays, err := parseIntSet(parts[1], 1, 7, nil)
		if err != nil {
			return "", err
		}
		return nextScanDate(now, start, func(date time.Time) bool {
			day := int(date.Weekday())
			if day == 0 {
				day = 7
			}
			return weekdays[day]
		})
	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("invalid monthly repeat rule")
		}
		days, err := parseIntSet(parts[1], -2, 31, map[int]bool{-1: true, -2: true})
		if err != nil {
			return "", err
		}
		if days[0] || days[-3] {
			return "", errors.New("invalid month day")
		}

		months := map[int]bool{}
		if len(parts) == 3 {
			months, err = parseIntSet(parts[2], 1, 12, nil)
			if err != nil {
				return "", err
			}
		}

		return nextScanDate(now, start, func(date time.Time) bool {
			month := int(date.Month())
			if len(months) > 0 && !months[month] {
				return false
			}

			day := date.Day()
			if days[day] {
				return true
			}

			lastDay := daysInMonth(date)
			return days[-1] && day == lastDay || days[-2] && day == lastDay-1
		})
	default:
		return "", errors.New("unsupported repeat rule")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	if value := r.FormValue("now"); value != "" {
		parsed, err := time.Parse(DateFormat, value)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsed
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}

func nextYearDate(now time.Time, start time.Time) string {
	date := start
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat)
		}
	}
}

func nextDayDate(now time.Time, start time.Time, interval int) string {
	date := start
	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(DateFormat)
		}
	}
}

func nextScanDate(now time.Time, start time.Time, match func(time.Time) bool) (string, error) {
	date := start.AddDate(0, 0, 1)
	limit := maxDate(dateOnly(now), dateOnly(start)).AddDate(5, 0, 0)

	for !dateOnly(date).After(limit) {
		if afterNow(date, now) && match(date) {
			return date.Format(DateFormat), nil
		}
		date = date.AddDate(0, 0, 1)
	}

	return "", errors.New("next date not found")
}

func parseIntSet(raw string, min int, max int, allowed map[int]bool) (map[int]bool, error) {
	result := map[int]bool{}
	if raw == "" {
		return result, errors.New("empty list")
	}

	for _, item := range strings.Split(raw, ",") {
		value, err := strconv.Atoi(item)
		if err != nil {
			return nil, err
		}
		if value < min || value > max {
			return nil, fmt.Errorf("value %d is out of range", value)
		}
		if value < 1 && (allowed == nil || !allowed[value]) {
			return nil, fmt.Errorf("value %d is not allowed", value)
		}
		result[value] = true
	}

	return result, nil
}

func afterNow(date time.Time, now time.Time) bool {
	return ymd(date) > ymd(now)
}

func ymd(date time.Time) int {
	return date.Year()*10000 + int(date.Month())*100 + date.Day()
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}

func maxDate(a time.Time, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func daysInMonth(date time.Time) int {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
