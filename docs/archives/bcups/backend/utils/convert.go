package utils

import (
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"io/ioutil"
	"strconv"
	"time"
)

func ConvertStringToInt(input string) (int64, error) {
	output, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		Log("error", err.Error())
		return 0, err
	}
	return output, nil
}

func ConvertStringToBool(input string) bool {
	output, err := strconv.ParseBool(input)
	if err != nil {
		return false
	}
	return output
}

func ConvertJsonStringToMap(jsonString string) (map[string]interface{}, error) {
	_map := make(map[string]interface{})
	err := json.Unmarshal([]byte(jsonString), &_map)
	if err != nil {
		Log("error", err.Error())
		return nil, err
	}
	return _map, nil
}

func CastJsonFileToModel(path string, model interface{}) error {
	if fileExists(path) {
		file, err := ioutil.ReadFile(path)
		if err != nil {
			Log("error", err.Error())
			return err
		} else {
			return json.Unmarshal(file, model)
		}
	} else {
		Log("warning", fmt.Sprintf("%s file does not exist", path))
		return nil
	}
}

func ConvertInterfaceToIntArrays(input []interface{}) []int {
	result := make([]int, len(input))
	for i, value := range input {
		switch typedValue := value.(type) {
		case int:
			result[i] = typedValue
			break
		default:
			fmt.Println("Not an int: ", value)
		}
	}
	return result
}

func ConvertIntToString(number int) string {
	return fmt.Sprintf("%d", number)
}

func ConvertInterfaceToInt(input interface{}) (int64, error) {
	if input == nil {
		return 0, errors.New("input is empty !")
	}
	str := fmt.Sprintf("%v", input)
	output, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		Log("error", err.Error())
		return 0, err
	}
	return output, nil
}

func GetTimeBody(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

func GetTimeWithoutHour(t time.Time) (int, time.Month, int) {
	year, month, day := time.Now().Date()

	return year, month, day
}

func ConvertToJalaiDate(timeStr string) string {
	tm, _ := time.Parse(config.DateTimeFormat, timeStr)
	var t time.Time = time.Date(tm.Year(), tm.Month(), tm.Day(), 0, 0, 0, 0, ptime.Iran())

	pt := ptime.New(t)

	return fmt.Sprintf("%d/%d/%d", pt.Year(), int(pt.Month()), pt.Day())
}

//
//type Month int
//
//const (
//	January Month = 1 + iota
//	February
//	March
//	April
//	May
//	June
//	July
//	August
//	September
//	October
//	November
//	December
//)
