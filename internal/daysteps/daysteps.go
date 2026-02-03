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

func (d *DaySteps) Parse(data string) error {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return errors.New("invalid format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps must be positive")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration must be positive")
	}

	d.Steps = steps
	d.Duration = duration
	return nil
}

func (d DaySteps) ActionInfo() (string, error) {
	if d.Steps <= 0 || d.Duration <= 0 || d.Weight <= 0 || d.Height <= 0 {
		return "", errors.New("invalid day steps data")
	}
	dist := spentenergy.Distance(d.Steps, d.Height)
	calories, err := spentenergy.WalkingSpentCalories(d.Steps, d.Weight, d.Height, d.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		d.Steps, dist, calories), nil
}
