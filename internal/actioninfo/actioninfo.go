// Пакет actioninfo реализует вывод общей информации обо всех тренировках и прогулках.
package actioninfo

import (
	"fmt"
	"log"
	"os"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Функция Info принимает слайс строк с данными о тренировках или прогулках
// и экземпляр одной из ваших структур Training или DaySteps
func Info(dataset []string, dp DataParser) {

	if len(dataset) == 0 {
		return
	}

	logFile, err := os.OpenFile("tracker.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}

	defer logFile.Close()

	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Println(err)
		}
	}

	res, err := dp.ActionInfo()
	if err != nil {
		log.Println(err)
	}

	fmt.Println(res)

}
