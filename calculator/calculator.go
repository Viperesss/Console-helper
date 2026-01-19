package calculator

import (
	"fmt"
)

func Add(a, b float64) float64 { //Сложение
	return a + b
}

func Sub(a, b float64) float64 { //Вычитание
	return a - b
}

func Mul(a, b float64) float64 { //Умножение
	return a * b
}

func Div(a, b float64) (float64, error) { //Умножение
	if b == 0 {
		return 0, fmt.Errorf("Деление на 0 невозможно")
	}
	return a / b, nil
}
