package daysteps

import (
	"fmt"
	"log"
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
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("Неверный формат переданной информации")
	}

	stepStr := parts[0]

	steps, err := strconv.Atoi(stepStr)
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	duractionStr := parts[1]
	duractions, err := time.ParseDuration(duractionStr)
	if err != nil {
		return 0, 0, err
	}
	if duractions <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	return steps, duractions, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duraction, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distanceMetr := float64(steps) * stepLength
	distanceKm := distanceMetr / mInKm

	//Доделать ккал
	kcal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duraction)
	if err != nil {
		return ""
	}

	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, kcal)
	return str
}
