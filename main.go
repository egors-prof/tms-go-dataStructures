package main

import (
	"fmt"
)

func sum(number1, number2 int) int {
	return number1 + number2
}

func divide(dividend, divisor int) (int, int) {
	result := dividend / divisor
	left := dividend - result*divisor
	return result, left
}
func callFuncDivide(f func(n1 int, n2 int) (int, int)) (int, int) {
	return f(9, 5)

}
func copySlice(initialSlice []int) []int {
	destinationSlice := make([]int, len(initialSlice))
	copy(destinationSlice, initialSlice)
	for i := 0; i < len(destinationSlice); i++ {
		destinationSlice[i] *= 2
	}
	return destinationSlice
}
func appendSlices(slice1, slice2 []int) []int {
	resultSlice := append(slice1, slice2...)
	return resultSlice
}
func countWord(slice []string) map[string]int {
	myMap := make(map[string]int)
	var count int
	for _, value := range slice {
		count = 0
		for i := 0; i < len(slice); i++ {
			if value == slice[i] {
				count++
			}
		}
		myMap[value] = count
	}
	return myMap
}

type Person struct {
	Name   string
	Salary int
}

func main() {
	//функции
	fmt.Printf("Sum of two integers : %d\n", sum(1, 2))
	result, left := divide(9, 5)
	fmt.Printf("Result of divide function : %d and %d\n", result, left)
	callResult, callLeft := callFuncDivide(divide)
	fmt.Printf("Result of divide function : %d and %d\n", callResult, callLeft)
	//массивы и срезы
	array := [5]int{1, 2, 3, 4, 5}
	fmt.Println(array)
	slice := make([]int, 0)
	slice = append(slice, 1)
	slice = append(slice, 2)
	slice = append(slice, 3)
	sliceCopy := copySlice(slice)
	fmt.Println(slice)
	fmt.Println(sliceCopy)
	fmt.Println("appending slices")
	resultSlice := appendSlices(slice, sliceCopy)
	fmt.Println(resultSlice)
	//карты
	myMap := make(map[string]int)
	myMap["Hanna"] = 10
	myMap["John"] = 20
	myMap["Mark"] = 30
	fmt.Println("My first map\n", myMap)

	mySlice := make([]string, 0)
	mySlice = append(mySlice, "Hanna")
	mySlice = append(mySlice, "shop")
	mySlice = append(mySlice, "John")
	mySlice = append(mySlice, "sausage")
	mySlice = append(mySlice, "Mark")
	mySlice = append(mySlice, "sausage")
	mySlice = append(mySlice, "shop")
	mySlice = append(mySlice, "sausage")
	fmt.Println(mySlice)
	fmt.Println(countWord(mySlice))

	delete(myMap, "Mark")
	_, exists := myMap["Mark"]
	fmt.Println(exists)
	_, exists = myMap["Hanna"]
	fmt.Println(exists)

}
