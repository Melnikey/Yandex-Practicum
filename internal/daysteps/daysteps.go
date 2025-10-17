package daysteps
import (
	"time"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"strconv"
	"strings"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	sliceData := strings.Split(datastring, ",")
	if len(sliceData) != 2 {
		return fmt.Errorf("неверное количество параметров")
	}
	ds.Duration, err = time.ParseDuration(sliceData[1])
	if err != nil {
    return fmt.Errorf("неверное количество времени")
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("некореектно указано время")
	}
	ds.Steps, err = strconv.Atoi(sliceData[0])
    if err != nil {
	return err
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("неверное количество шагов")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
        return "", fmt.Errorf("количество шагов должно быть больше нуля")
    }
    if ds.Weight <= 0 {
        return "", fmt.Errorf("вес должен быть больше нуля")
    }
    if ds.Height <= 0 {
        return "", fmt.Errorf("рост должен быть больше нуля")
    }
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps,ds.Weight,ds.Height,ds.Duration)
	if err != nil {
	return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, cal), nil
}
