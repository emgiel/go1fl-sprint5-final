// В пакете trainings будет реализован функционал по разбору строки с данными о тренировках
// и формирования строки с информацией о них.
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

// Parse парсит строку с данными формата "3456,Ходьба,3h00m"
// и записывает данные в соответствующие поля структуры Training.
func (t *Training) Parse(datastring string) (err error) {

	inputData := strings.Split(datastring, ",")
	if len(inputData) != 3 {
		return errors.New("не верный формат")
	}

	steps, err := strconv.Atoi(inputData[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("не верные шаги")
	}
	t.Steps = steps

	duration, err := time.ParseDuration(inputData[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("не верная продолжительность")
	}
	t.Duration = duration

	if len(inputData[1]) == 0 {
		return errors.New("не верный тип активности")
	}
	t.TrainingType = inputData[1]

	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке,
// исходя из того, какой тип тренировки был передан.
func (t Training) ActionInfo() (string, error) {

	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	ms := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var totCa float64

	switch t.TrainingType {
	case "Бег":
		ca, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		totCa = ca
	case "Ходьба":
		ca, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		totCa = ca
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	resString := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %0.2f ч.\n"+
			"Дистанция: %0.2f км.\n"+
			"Скорость: %0.2f км/ч\n"+
			"Сожгли калорий: %0.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		ms,
		totCa,
	)

	return resString, nil
}
