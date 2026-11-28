package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	dataString := strings.Split(datastring, ",")
	if len(dataString) != 3 {
		return errors.New("количество данных должно быть равно 3")
	}
	stepsInt, err := strconv.Atoi(dataString[0])
	if err != nil {
		return errors.New("ошибка преобразования исходных данных в строку")
	}
	if stepsInt <= 0 {
		return errors.New("передано отрицательное или нулевое значение шагов в исходных данных")
	}
	t.Steps = stepsInt
	t.TrainingType = dataString[1]
	duration, err := time.ParseDuration(dataString[2])
	if err != nil {
		return errors.New("ошибка преобразования исходных данных в продолжительность")
	}
	if duration <= 0 {
		return errors.New("передано отрицательное или нулевое значение продолжительности в исходных данных")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var call float64
	var errCall error

	switch t.TrainingType {
	case "Ходьба":
		call, errCall = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		call, errCall = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		err := fmt.Errorf("неизвестный тип тренировки")
		return "", err
	}
	if errCall != nil {
		return "", errCall
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, call)
	return result, nil
}
