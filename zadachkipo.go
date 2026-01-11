package main

import "fmt"

func zd1() {
	var name string
	name = "vasya"
	fmt.Println("Привет", name)
}
func zd2() {
	a, b := 10, 3
	fmt.Println("Сумма:", a+b)
	fmt.Println("Разность:", a-b)
	fmt.Println("Произведение:", a*b)
}
func zd3() {
	var age int
	var price float64
	var isOnline bool
	fmt.Printf("%#v\n %#v\n %#v\n ", age, price, isOnline)
}
func zd4(x int) bool {
	if x > 0 {
		return true
	}
	return false
}
func zd5(a, b int) {

	if a > b {
		fmt.Println("a больше b")
	} else if a < b {
		fmt.Println("a меньше b")
	} else {
		fmt.Println("a равно b")
	}
}
func zd6() {
	var n int
	if n%2 == 0 {
		fmt.Println(true)
	} else {
		fmt.Println(false)
	}
}
func zd7() {
	age := 20
	if age >= 18 && age <= 65 {
		fmt.Println(true)
	} else {
		fmt.Println(false)
	}
}
func zd8() {
	isAdmin := true
	isBlocked := false
	if isAdmin && !isBlocked {
		fmt.Println(true)
	} else {
		fmt.Println(false)
	}
}
func zd9(x int) {
	if x > 0 {
		fmt.Println("Положительное")
	} else if x < 0 {
		fmt.Println("Отрицательное")
	} else {
		fmt.Println("Ноль")
	}
}
func zd10() {
	score := 85
	if score >= 90 && score <= 100 {
		fmt.Println("Отлично")
	} else if score >= 70 && score < 90 {
		fmt.Println("Хорошо")
	} else if score >= 50 && score < 70 {
		fmt.Println("Удовлетворительно")
	} else if score >= 0 && score < 50 {
		fmt.Println("плохо")
	} else {
		fmt.Println("Недопустимый балл")
	}
}
func zd11() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
}
func zd12() {
	sum := 0
	var n int = 100
	for i := 1; i <= n; i++ {
		sum += i
	}
	fmt.Println("Сумма от 1 до 100:", sum)
}
func zd13() {
	for i := 20; i >= 1; i-- {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}
func zd14() {
	var n int = 5
	if n%n == 0 || n%1 == 0 {
		fmt.Println(true)
	} else {
		fmt.Println(false)
	}
}
