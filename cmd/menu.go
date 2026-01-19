// Отображение меню
// Ввод пользователя
// Вызов нужных пакетов
package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/Viperesss/console-helper/calculator"
	"github.com/Viperesss/console-helper/textutils"
	"github.com/Viperesss/console-helper/timeutils"
)

func Run() {
	for {
		fmt.Printf("\n1 - Калькулятор \n2 - Работа с текстом \n3 - Работа с датой \n0 - Выход\n")

		input, err := StringReader()
		if err != nil {
			log.Fatal(err)
		}

		num, err := strconv.Atoi(input)
		if err != nil {
			log.Fatal(err)
		}

		switch num {
		case 1:
			fmt.Print("Введите два числа: ")
			input, err = StringReader()
			if err != nil {
				log.Fatal(err)
			}

			array := strings.Fields(input)
			if len(array) != 2 {
				fmt.Print("Ошибка, введите два числа\n")
				break
			}
			num1, err := strconv.ParseFloat(array[0], 64)
			if err != nil {
				log.Fatal(err)
			}
			num2, err := strconv.ParseFloat(array[1], 64)
			if err != nil {
				log.Fatal(err)
			}

			fmt.Printf("Результат сложения %0.2f и %0.2f - это %0.2f\n", num1, num2, calculator.Add(num1, num2))
			fmt.Printf("Результат вычитания %0.2f и %0.2f - это %0.2f\n", num1, num2, calculator.Sub(num1, num2))
			fmt.Printf("Результат умножения %0.2f на %0.2f - это %0.2f\n", num1, num2, calculator.Mul(num1, num2))

			mul, err := calculator.Div(num1, num2)
			if err != nil {
				log.Fatal(err)
			} else {
				fmt.Printf("Результат деления %0.2f на %0.2f - это %0.2f\n", num1, num2, mul)
			}

		case 2:
			fmt.Print("Введите строку: ")
			input, err = StringReader()
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Ваша строка в верхнем регистре: %q\n", textutils.ToUpper(input))
			fmt.Printf("Ваша перевернутая строка: %q\n", textutils.Reverse(input))
			fmt.Printf("Количество слов в вашей строке: : %d\n", textutils.WordCount(input))

		case 3:
			fmt.Print("Время прямо сейчас: ", timeutils.NowString())

		case 0:
			return
		default:
			fmt.Println("Выберите опцию из списка")
		}

	}

}

func StringReader() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	input = strings.TrimSpace(input)
	return input, err
}
