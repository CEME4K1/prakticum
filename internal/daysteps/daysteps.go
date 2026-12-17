package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("Incorrect length of received data")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, errors.New("The number of steps must be greater than 0")
	}

	trainTime, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}

	if trainTime <= 0 {
		return 0, 0, errors.New("The duration of training must be greater than 0")
	}
	return steps, trainTime, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, trainTime, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	walkDistance := float64(steps) * stepLength
	walkDistanceKM := walkDistance / mInKm

	kkal, err := spentcalories.WalkingSpentCalories(steps, weight, height, trainTime)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, walkDistanceKM, kkal)
}
