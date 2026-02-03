package spentenergy

import (
	"errors"
	"time"
)

// Distance возвращает дистанцию в километрах по количеству шагов и росту.
// Формула: steps * height * 0.00045
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	return float64(steps) * height * 0.00045
}

// MeanSpeed возвращает среднюю скорость в км/ч
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

// RunningSpentCalories возвращает сожжённые калории при беге: speed * weight * hours
func RunningSpentCalories(steps int, weight float64, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters")
	}
	speed := MeanSpeed(steps, height, duration)
	calories := speed * weight * duration.Hours()
	return calories, nil
}

// WalkingSpentCalories возвращает сожжённые калории при ходьбе: 0.5 * speed * weight * hours
func WalkingSpentCalories(steps int, weight float64, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters")
	}
	speed := MeanSpeed(steps, height, duration)
	calories := 0.5 * speed * weight * duration.Hours()
	return calories, nil
}
