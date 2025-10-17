package trainings
import (
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"time"
	"strconv"
	"strings"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"fmt"
)
type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	sliceData := strings.Split(datastring, ",")
	if len(sliceData) != 3 {
		return fmt.Errorf("неверное количество параметров")
	}
	t.Steps, err = strconv.Atoi(sliceData[0])
    if err != nil {
	return err
	}
	t.TrainingType = sliceData[1]
	t.Duration, err = time.ParseDuration(sliceData[2])
	if err != nil {
    return err
	}
    if t.Duration <= 0 {
		return fmt.Errorf("некореектно указано время")
	}
    if t.Steps <= 0 {
		return fmt.Errorf("неверное количество шагов")
	}
	return err
}

func (t Training) ActionInfo() (string, error) {
    dist := spentenergy.Distance(t.Steps, t.Height)
    meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
    var cal float64

    switch t.TrainingType {
    case "Ходьба":
        calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
        cal = calories
        if err != nil {
            return "", err
        }
    case "Бег":
        calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
        cal = calories
        if err != nil {
            return "", err
        }
    default:
        return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
    }

    return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", 
        t.TrainingType, t.Duration.Hours(), dist, meanSpeed, cal), nil
}
