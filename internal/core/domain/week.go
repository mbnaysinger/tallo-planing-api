package domain

import (
	"fmt"
	"time"
)

// WeekFromDate calcula a semana ISO ("2026-W29") a partir de uma data "YYYY-MM-DD".
// A semana é sempre derivada da data no servidor — nunca confiada do cliente.
func WeekFromDate(date string) (string, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", fmt.Errorf("data inválida %q: esperado formato YYYY-MM-DD", date)
	}
	year, week := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", year, week), nil
}

// SameWeek indica se duas datas pertencem à mesma semana ISO.
func SameWeek(dateA, dateB string) (bool, error) {
	weekA, err := WeekFromDate(dateA)
	if err != nil {
		return false, err
	}
	weekB, err := WeekFromDate(dateB)
	if err != nil {
		return false, err
	}
	return weekA == weekB, nil
}
