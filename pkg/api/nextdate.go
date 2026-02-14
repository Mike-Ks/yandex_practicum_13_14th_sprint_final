// nextdate.go может содержать написанную функцию NextDate()
// и обработчик запросов для api/nextdate
package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const tlayout = "20060102"
const maxdays = 400

// использовать функцию time.AddDate(), которая добавляет ко времени указанное количество лет, месяцев и дней
// в цикле вызывать AddDate до тех пор, пока дата не станет больше времени now
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", fmt.Errorf("event not repeatable")
	}

	date, err := time.Parse(tlayout, dstart)
	if err != nil {
		return "", err
	}

	//логика для y
	if repeat == "y" {

		date = date.AddDate(1, 0, 0)

		for !afterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}
		return date.Format(tlayout), nil
	}

	splitted := strings.Fields(repeat)

	//логика для d
	if len(splitted) != 2 {
		return "", fmt.Errorf("invalid repeat format")
	}

	if splitted[0] != "d" {
		return "", fmt.Errorf("invalid repeat format")
	}

	interval, err := strconv.Atoi(splitted[1])
	if err != nil {
		return "", err
	}

	if interval < 1 || interval > maxdays {
		return "", fmt.Errorf("interval must be 1..%d", maxdays)
	}

	date = date.AddDate(0, 0, interval)

	for !afterNow(date, now) {
		date = date.AddDate(0, 0, interval)
	}

	return date.Format(tlayout), nil
}

// функция, которая будет возвращать true, если первая дата больше второй
func afterNow(date, now time.Time) bool {
	// нормализация времени
	y1, m1, d1 := date.Date()
	dateN := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)

	y2, m2, d2 := now.Date()
	nowN := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)

	return dateN.After(nowN)
}
