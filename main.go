package main

import "fmt"

var sum int

func main() {
	numbers := []int{}
	fmt.Print("input five numbers: ")

	for i := 0; i < 5; i++ {
		var num int
		fmt.Printf("input number %v", i+1)
		if _, err := fmt.Scan(&num); err != nil {
			fmt.Println("can't get numbers")

			return
		}
		numbers = append(numbers, num)
	}
	// var sum int
	for _, num := range numbers {
		sumAllNumbers(num)
	}
	lenth := len(numbers)
	avg := average(lenth)
	maxNum := maximumNumber(numbers)
	fmt.Printf("len %T", len(numbers))
	fmt.Println("your input numbers ", numbers)
	fmt.Println("sum of all numbers :", sum)
	fmt.Println("average: ", avg)
	fmt.Println("maximum", maxNum)
}

func average(lenth int) float64 {
	return float64(sum) / float64(lenth)

	// fmt.Println("total", lenth)
}
func sumAllNumbers(number int) int {
	result := sum + number
	sum = result
	return sum
}

func maximumNumber(numbers []int) int {
	max := 0

	for _, num := range numbers {

		if num > max {
			max = num
		}

	}
	return max

}
