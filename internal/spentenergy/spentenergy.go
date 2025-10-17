package spentenergy

import (
	"time"
	"fmt"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
        return 0, fmt.Errorf("количество шагов должно быть больше нуля")
    }
    if weight <= 0 {
        return 0, fmt.Errorf("вес должен быть больше нуля")
    }
    if height <= 0 {
        return 0, fmt.Errorf("рост должен быть больше нуля")
    }
	if duration <= 0 {
    fmt.Println("Неверное время")
    return 0, fmt.Errorf("продолжительность не может быть отрицательной или нулевой")
	}
	meanSpeed := MeanSpeed(steps,height,duration)
	return (weight * meanSpeed * float64(duration.Minutes())) / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
        return 0, fmt.Errorf("количество шагов должно быть больше нуля")
    }
    if weight <= 0 {
        return 0, fmt.Errorf("вес должен быть больше нуля")
    }
    if height <= 0 {
        return 0, fmt.Errorf("рост должен быть больше нуля")
    }
	if duration <= 0 {
    fmt.Println("Неверное время")
    return 0, fmt.Errorf("продолжительность не может быть отрицательной или нулевой")
	}
	meanSpeed := MeanSpeed(steps,height,duration)
	return (weight * meanSpeed * float64(duration.Minutes())) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / float64(duration.Hours())
}

func Distance(steps int, height float64) float64 {
	return stepLengthCoefficient * height * float64(steps) /mInKm
}
