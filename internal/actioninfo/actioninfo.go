package actioninfo

import "fmt"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			continue
		}

		fmt.Println(info)
	}
}
