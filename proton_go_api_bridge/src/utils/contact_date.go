package utils

import (
	"strconv"
	"strings"
	"time"
)

// ParseContactDate reads a complete vCard date or a date without a year.
func ParseContactDate(value string) (year string, month time.Month, day int, ok bool) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "--") {
		value = value[2:]
		if len(value) == 5 && value[2] == '-' {
			value = value[:2] + value[3:]
		}
	} else {
		if len(value) == 10 && value[4] == '-' && value[7] == '-' {
			value = value[:4] + value[5:7] + value[8:]
		}
		if len(value) != 8 {
			return "", 0, 0, false
		}
		year, value = value[:4], value[4:]
	}
	if len(value) != 4 {
		return "", 0, 0, false
	}
	for _, digit := range year + value {
		if digit < '0' || digit > '9' {
			return "", 0, 0, false
		}
	}

	validationYear := 2000
	if year != "" {
		validationYear, _ = strconv.Atoi(year)
		if validationYear == 0 {
			return "", 0, 0, false
		}
	}
	monthNumber, _ := strconv.Atoi(value[:2])
	day, _ = strconv.Atoi(value[2:])
	month = time.Month(monthNumber)
	date := time.Date(validationYear, month, day, 0, 0, 0, 0, time.UTC)
	return year, month, day, date.Year() == validationYear && date.Month() == month && date.Day() == day
}
