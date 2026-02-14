package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	if len(datastring) == 0 {
		return fmt.Errorf("datastring is void")
	}
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("incorrect datastring format")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return
	}
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return
	}
	if steps <= 0 || duration <= 0 {
		err = fmt.Errorf("incorrect steps - %v and duration - %v args", steps, duration)
		return
	}
	t.Steps = steps
	t.TrainingType = parts[1]
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	var (
		calories float64
		err      error
	)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		calories = 0
		err = fmt.Errorf("incorrect training type")
		return "", err
	}
	res := fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories)
	return res, nil
}
