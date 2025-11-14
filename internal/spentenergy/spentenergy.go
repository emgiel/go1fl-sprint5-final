// spentenergy содержит функции для расчёта потраченных калорий при ходьбе, беге,
// а также функции для расчёта средней скорости и дистанции.
package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories считает потраченные калории при прогулке
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 {
		return 0, errors.New("некорректная продолжительность прогулки")
	}

	if steps <= 0 {
		return 0, errors.New("некорректное количество шагов")
	}

	if weight <= 0 {
		return 0, errors.New("некорректный вес")
	}

	if height <= 0 {
		return 0, errors.New("некорректный рост")
	}

	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / 60 * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories считает потраченные калории при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 {
		return 0, errors.New("некорректная продолжительность бега")
	}

	if steps <= 0 {
		return 0, errors.New("некорректное количество шагов")
	}

	if weight <= 0 {
		return 0, errors.New("некорректный вес")
	}

	if height <= 0 {
		return 0, errors.New("некорректный рост")
	}

	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

// MeanSpeed принимает количество шагов steps, рост пользователя height
// и продолжительность активности duration  и возвращает среднюю скорость.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	return Distance(steps, height) / duration.Hours()
}

// Distance принимает количество шагов и рост пользователя в метрах,
// а возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	return (height * stepLengthCoefficient) * float64(steps) / mInKm
}
