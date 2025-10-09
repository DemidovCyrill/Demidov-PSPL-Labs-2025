package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func vvod(a *float64, b *float64, c *float64) bool {

	fmt.Println("Введите 3 коеффициента биквадратного уравнения через пробел со знаком")
	fmt.Println("В формате: ax^4 + bx^2 + c		(Вы вводите только коеффициенты, будут обработаны только первые 3)")
	fmt.Scan(a, b, c)

	if *a == 0 {
		return false
	}

	fmt.Printf("Уравнение: %.2fx⁴ + %.2fx² + %.2f = 0\n", *a, *b, *c)
	return true
}

func vvod_cons(a *float64, b *float64, c *float64) {
	var err error

	*a, err = strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[1])
		return
	}
	*b, err = strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[2])
		return
	}
	*c, err = strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[3])
		return
	}

	if *a == 0 {
		fmt.Println("Коеффициент при x⁴ равняется нулю!")
		fmt.Println("Ошибка формата!")
		return
	}
	fmt.Printf("Уравнение: %.2fx⁴ + %.2fx² + %.2f = 0\n", *a, *b, *c)
}

func main() {

	//Алгоритм:

	var a, b, c float64 //создаём переменные коеффициентов

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Неверное число аргументов при передачи через консоль!!!\n\n")
			if !vvod(&a, &b, &c) {
				fmt.Println("Коеффициент при x⁴ равняется нулю!")
				fmt.Println("Ошибка формата!")
				return
			}
		}
	}() //обрабатываем коректность введёных значений

	vvod_cons(&a, &b, &c)

	D := math.Pow(b, 2) - 4*a*c
	//создаём и считаем дискременант
	if D < 0 {
		fmt.Println("Не имеет решений")
		return
	}
	x1 := math.Abs((-b + math.Sqrt(D)) / (2 * a))
	fmt.Println("±", x1)
	x2 := math.Abs((-b - math.Sqrt(D)) / (2 * a))
	if x1 != x2 {
		fmt.Println("±", x2)
	}
	//вывод ответов взависимости от дискременанта

}
