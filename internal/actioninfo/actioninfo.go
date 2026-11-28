package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, dataString := range dataset {
		err := dp.Parse(dataString)
		if err != nil {
			log.Println("Ошибка парсинга данных", err)
			continue
		}
		activityInfo, err := dp.ActionInfo()
		if err != nil {
			log.Println("Ошибка формирования информации", err)
			continue
		}
		fmt.Println(activityInfo)
	}
}
