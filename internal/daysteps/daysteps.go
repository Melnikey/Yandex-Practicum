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
	if len(sliceData) != 3 {
		return err
	}
	ds.Steps, err = strconv.Atoi(sliceData[0])
    if err != nil {
	return err
	}
	ds.Duration, err = time.ParseDuration(sliceData[1])
	if err != nil {
    return err
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps,ds.Weight,ds.Height,ds.Duration)
	if err != nil {
	return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.", ds.Steps, dist, cal), nil

}
