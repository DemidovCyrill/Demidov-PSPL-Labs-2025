package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func (e *Equation) Println() {
	fmt.Printf("Уравнение: %.2fx⁴ + %.2fx² + %.2f = 0\n", e.a, e.b, e.c)
}

func (e *Equation) VvodCons() bool {
	var a, b, c float64
	var err error

	if len(os.Args) != 4 {
		fmt.Println("несоотвектсвие количества коеффициентов")
		return false
	}

	a, err = strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[1])
		return false
	}
	b, err = strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[2])
		return false
	}
	c, err = strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Printf("Ошибка: '%s' не является числом\n", os.Args[3])
		return false
	}
	if a == 0 {
		return false
	}
	e.a = a
	e.b = b
	e.c = c
	return true
}

func (e *Equation) VvodKlav() {
	var a, b, c float64

	fmt.Println("Введите 3 коеффициента биквадратного уравнения через пробел со знаком")
	fmt.Println("В формате: ax^4 + bx^2 + c		(Вы вводите только коеффициенты, будут обработаны только первые 3)")
	fmt.Scan(&a, &b, &c)

	if a == 0 {
		return
	}

	e.a = a
	e.b = b
	e.c = c
}

func (e *Equation) Discriminant() {
	e.D = math.Pow(e.b, 2) - 4*e.a*e.c
}

func (e Equation) PrintOtv() {
	if e.D < 0 {
		fmt.Println("Нет корней")
		return
	}
	var x1, x2 float64
	x1 = math.Abs(-e.b+math.Sqrt(e.D)) / (2 * e.a)
	x2 = math.Abs(-e.b-math.Sqrt(e.D)) / (2 * e.a)
	fmt.Println("±", x1)
	if x1 != x2 {
		fmt.Println("±", x2)
	}
}

type Equation struct {
	a float64
	b float64
	c float64
	D float64
}

func main() {

	//Алгоритм

	var eq Equation //создаём класс и определяем все переменные

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Ошибка в вводе с косольной строки")
			eq.VvodKlav()
		}
	}()

	if !eq.VvodCons() { //обрабатывем ввод с консоли
		fmt.Println("Ошибка в вводе с косольной строки")
		eq.VvodKlav() //если плохая обработка с консоли, то обрабатываем с клавиатуры
	}
	eq.Println()
	eq.Discriminant() //вычислем дискрменант
	eq.PrintOtv()     //вывод всех корней
}
