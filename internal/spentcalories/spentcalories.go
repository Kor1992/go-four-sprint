package spentcalories

import (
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
	parse := strings.Split(data, ",")

	if len(parse) != 3 {
		return 0, "", 0, fmt.Errorf("неверно переданы данные")
	}

	steps, err := strconv.Atoi(parse[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("шаги должны быть положительны")
	}

	activity := strings.TrimSpace(parse[1])
	if activity == "" {
		return 0, "", 0, fmt.Errorf("не задан вид активности")
	}

	duractionStr := strings.TrimSpace(parse[2])
	duraction, err := time.ParseDuration(duractionStr)
	if err != nil {
		return 0, "", 0, err
	}
	if duraction <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	return steps, activity, duraction, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	lenMetr := float64(steps) * stepLen
	lenKm := lenMetr / mInKm
	return lenKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)

	hours := duration.Hours()
	if hours == 0 {
		return 0
	}

	return distance / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	activity = strings.ToLower(strings.TrimSpace(activity))

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	hours := duration.Hours()

	switch activity {
	case "бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			hours, dist, speed, calories), nil

	case "ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			hours, dist, speed, calories), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительный")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительна")
	}

	speed := meanSpeed(steps, height, duration)

	minuts := duration.Minutes()
	kcal := (weight * speed * minuts) / minInH
	return kcal, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительный")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительна")
	}

	speed := meanSpeed(steps, height, duration)
	min := duration.Minutes()
	kcal := (weight * speed * min) / minInH
	return kcal * float64(walkingCaloriesCoefficient), nil
}
