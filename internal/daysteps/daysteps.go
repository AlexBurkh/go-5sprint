package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	if len(datastring) == 0 {
		return fmt.Errorf("datastring is void")
	}
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("incorrect datastring format")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return
	}
	if steps <= 0 || duration <= 0 {
		err = fmt.Errorf("incorrect steps - %v and duration - %v args", steps, duration)
		return
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Weight <= 0 || ds.Height <= 0 || ds.Steps <= 0 {
		return "", fmt.Errorf("incorrect weight - %v or height - %v, or steps - %v", ds.Weight, ds.Height, ds.Steps)
	}
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %v.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
