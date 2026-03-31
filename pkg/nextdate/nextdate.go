package nextdate

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Константа формата даты, чтобы не дублировать её
const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Если правило пустое — это ошибка для этой функции
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	// Парсим дату начала задачи
	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %w", err)
	}

	// Разбиваем правило "d 5" на ["d", "5"]
	parts := strings.Fields(repeat)
	rule := parts[0]

	var next time.Time

	switch rule {
	case "d": // Правило "через n дней"
		if len(parts) < 2 {
			return "", errors.New("days interval not specified")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days > 400 {
			return "", errors.New("invalid days interval (max 400)")
		}

		next = start
		// Цикл, пока не перешагнем дату "now"
		for {
			next = next.AddDate(0, 0, days)
			if next.After(now) {
				break
			}
		}

	case "y": // Правило "каждый год"
		next = start
		for {
			next = next.AddDate(1, 0, 0)
			if next.After(now) {
				break
			}
		}

	default:
		// Если пришли правила w или m, которые мы не делаем
		return "", errors.New("unsupported repeat format")
	}

	return next.Format(DateFormat), nil
}
