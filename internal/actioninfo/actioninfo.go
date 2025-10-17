package actioninfo
import(
	"fmt"
)
type DataParser interface {
    Parse(datastring string) error
    ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
    for _, value := range dataset {
        err := dp.Parse(value)
        if err != nil {
            fmt.Println("Ошибка парсинга:", err)
            continue
        }
        info, err := dp.ActionInfo()
        if err != nil {
            fmt.Println("Ошибка получения информации об активности:", err)
        } else {
            fmt.Println(info)
        }
    }
}






