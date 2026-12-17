package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("Incorrect length of received data")
	}

	activity := parts[1]

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("The number of steps must be greater than 0")
	}

	trainTime, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	if trainTime <= 0 {
		return 0, "", 0, errors.New("The training duration cannot be 0 or less")
	}

	return steps, activity, trainTime, nil

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	stepLength := height * stepLengthCoefficient

	distanceTraveled := (stepLength * float64(steps)) / float64(mInKm)

	return distanceTraveled
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)

	averageSpeed := dist / duration.Hours()

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch activity {
	case "Бег":
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, duration)
		runningKkal, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), dist, averageSpeed, runningKkal), nil
	case "Ходьба":
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, duration)
		walkingKkal, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), dist, averageSpeed, walkingKkal), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("The number of steps must be greater than 0")
	}

	if weight <= 0 || height <= 0 {
		return 0, errors.New("Height/weight data cannot be <= 0")
	}

	if duration <= 0 {
		return 0, errors.New("Time cannot be <= 0")
	}

	minutesDuration := duration.Minutes()
	kkal := meanSpeed(steps, height, duration)

	runningKkal := (weight * kkal * float64(minutesDuration)) / float64(minInH)

	return runningKkal, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("The number of steps must be greater than 0")
	}

	if weight <= 0 || height <= 0 {
		return 0, errors.New("Height/weight data cannot be <= 0")
	}

	if duration <= 0 {
		return 0, errors.New("Time cannot be <= 0")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	walkingKkal := ((weight * averageSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient

	return walkingKkal, nil
}
