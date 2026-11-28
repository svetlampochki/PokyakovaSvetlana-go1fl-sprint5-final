package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	dataString := strings.Split(datastring, ",")
	if len(dataString) != 2 {
		return errors.New("количество данных должно быть равно 2")
	}
	stepsInt, err := strconv.Atoi(dataString[0])
	if err != nil {
		return errors.New("ошибка преобразования исходных данных в строку")
	}
	if stepsInt <= 0 {
		return errors.New("передано отрицательное или нулевое значение шагов в исходных данных")
	}
	ds.Steps = stepsInt
	duration, err := time.ParseDuration(dataString[1])
	if err != nil {
		return errors.New("ошибка преобразования исходных данных в продолжительность")
	}
	if duration <= 0 {
		return errors.New("передано отрицательное или нулевое значение продолжительности в исходных данных")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	call, errCall := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if errCall != nil {
		return "", errCall
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, call)
	return result, nil
}
