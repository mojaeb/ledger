package utils

import (
	"fmt"
	"math"
)

func CountDigits(i int) (count int) {
	for i != 0 {
		i /= 10
		count = count + 1
	}
	return count
}

func ConcatIntegers(firstIndex interface{}, number interface{}) (int, error) {
	n := fmt.Sprintf("%d%s", firstIndex, number)
	result, err := ConvertStringToInt(n)
	if err != nil {
		return 0, err
	}
	return int(result), nil
}

func ConcatStringsToInt(firstIndex int, number string) (int, error) {
	n := fmt.Sprintf("%d%s", firstIndex, number)
	result, err := ConvertStringToInt(n)
	if err != nil {
		return 0, err
	}
	return int(result), nil
}

func RoundAmount(inputAmount float64) float64 {
	return math.Round(inputAmount)
}
