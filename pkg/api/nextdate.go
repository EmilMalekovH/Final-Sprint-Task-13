package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/db"
)

// afterNow проверяет, находится ли первая дата позже второй.
func afterNow(date, now time.Time) bool {
	return date.Format(db.DateFormat) > now.Format(db.DateFormat)
}

// NextDate вычисляет следующую дату выполнения задачи по правилу повторения.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(db.DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата: %w", err)
	}

	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("правило повторения не указано")
	}

	switch parts[0] {
	case "d":
		return nextDateByDays(date, now, parts)
	case "y":
		return nextDateByYear(date, now, parts)
	case "w":
		return nextDateByWeek(date, now, parts)
	case "m":
		return nextDateByMonth(date, now, parts)
	default:
		return "", errors.New("неподдерживаемый формат правила повторения")
	}
}

// nextDateByDays вычисляет следующую дату для правила повторения по дням.
func nextDateByDays(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат правила d")
	}

	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > 400 {
		return "", errors.New("интервал должен быть от 1 до 400 дней")
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(db.DateFormat), nil
		}
	}
}

// nextDateByYear вычисляет следующую дату для ежегодного повторения.
func nextDateByYear(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", errors.New("неверный формат правила y")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(db.DateFormat), nil
		}
	}
}

// nextDateByWeek вычисляет следующую дату по дням недели.
func nextDateByWeek(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат правила w")
	}

	var weekdays [8]bool

	for _, value := range strings.Split(parts[1], ",") {
		day, err := strconv.Atoi(value)
		if err != nil || day < 1 || day > 7 {
			return "", errors.New("день недели должен быть от 1 до 7")
		}

		weekdays[day] = true
	}

	nowDate, _ := time.Parse(db.DateFormat, now.Format(db.DateFormat))
	if date.Before(nowDate) {
		date = nowDate
	}

	for i := 0; i < 7; i++ {
		date = date.AddDate(0, 0, 1)

		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}

		if weekdays[weekday] && afterNow(date, now) {
			return date.Format(db.DateFormat), nil
		}
	}

	return "", errors.New("не удалось вычислить следующую дату")
}

// nextDateByMonth вычисляет следующую дату по дням и месяцам.
func nextDateByMonth(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 && len(parts) != 3 {
		return "", errors.New("неверный формат правила m")
	}

	var days [32]bool
	lastDay := false
	secondLastDay := false

	for _, value := range strings.Split(parts[1], ",") {
		day, err := strconv.Atoi(value)
		if err != nil {
			return "", errors.New("неверный день месяца")
		}

		switch {
		case day >= 1 && day <= 31:
			days[day] = true
		case day == -1:
			lastDay = true
		case day == -2:
			secondLastDay = true
		default:
			return "", errors.New("недопустимый день месяца")
		}
	}

	var months [13]bool
	useMonths := false

	if len(parts) == 3 {
		useMonths = true

		for _, value := range strings.Split(parts[2], ",") {
			month, err := strconv.Atoi(value)
			if err != nil || month < 1 || month > 12 {
				return "", errors.New("месяц должен быть от 1 до 12")
			}

			months[month] = true
		}
	}

	nowDate, _ := time.Parse(db.DateFormat, now.Format(db.DateFormat))
	if date.Before(nowDate) {
		date = nowDate
	}

	for i := 0; i < 366*10; i++ {
		date = date.AddDate(0, 0, 1)

		if useMonths && !months[int(date.Month())] {
			continue
		}

		day := date.Day()

		last := time.Date(
			date.Year(),
			date.Month()+1,
			0,
			0, 0, 0, 0,
			date.Location(),
		).Day()

		matches := days[day]

		if lastDay && day == last {
			matches = true
		}

		if secondLastDay && day == last-1 {
			matches = true
		}

		if matches && afterNow(date, now) {
			return date.Format(db.DateFormat), nil
		}
	}

	return "", errors.New("не удалось вычислить следующую дату")
}

// nextDateHandler обрабатывает запросы к /api/nextdate.
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	nowValue := r.FormValue("now")
	if nowValue != "" {
		parsedNow, err := time.Parse(db.DateFormat, nowValue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		now = parsedNow
	}

	next, err := NextDate(
		now,
		r.FormValue("date"),
		r.FormValue("repeat"),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprint(w, next)
}
