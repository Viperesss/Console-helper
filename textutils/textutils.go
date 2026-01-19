package textutils

import (
	"strings"
)

func ToUpper(s string) string { // Перевод в верхний регистр
	return strings.ToUpper(s)
}

func Reverse(s string) string { // переворот строки
	array := []byte(s)
	var result string
	for i := len(s) - 1; i >= 0; i-- {
		result += string(array[i])
	}
	return string(result)
}

func WordCount(s string) int { // счетчик слов
	return len(strings.Fields(s))
}
