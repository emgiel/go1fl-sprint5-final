// В  пакете daysteps реализуется функционал для парсинга строки с данными о прогулках
// и формирования строки с информацией о них.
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

// Parse парсит строку с данными формата "678,0h50m"
// и записывает данные в соответствующие поля структуры DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {

	inputData := strings.Split(datastring, ",")
	if len(inputData) != 2 {
		return errors.New("не верный формат")
	}

	steps, err := strconv.Atoi(inputData[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("не верные шаги")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(inputData[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("не верная продолжительность")
	}
	ds.Duration = duration

	return nil
}

// ActionInfo формирует и возвращает строку с данными о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {

	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	res := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %0.2f км.\n"+
			"Вы сожгли %0.2f ккал.\n",
		ds.Steps,
		dist,
		cal,
	)

	return res, nil
}
