package main

import "fmt"

func main() {
	// numbers := []int{}
	fmt.Print("enter how many number you want to calculate : ")
	var sliceLength int
	if _, err := fmt.Scan(&sliceLength); err != nil {
		fmt.Println("can't get number")
		return
	}
	if sliceLength <= 0 {
		fmt.Println("enter a valid positiv number")
		return
	}

	// for i := 0; i < 5; i++ {
	// 	var num int
	// 	fmt.Printf("input number %v", i+1)
	// 	if _, err := fmt.Scan(&num); err != nil {
	// 		fmt.Println("can't get numbers")

	// 		return
	// 	}
	// 	numbers = append(numbers, num)
	// }

	numbers := make([]int, sliceLength)

	for i, _ := range numbers {
		fmt.Print("enter a number: ")
		if _, err := fmt.Scan(&numbers[i]); err != nil {
			fmt.Println("can't get numbers")
			return
		}
	}

	sum := sumAllNumbers(numbers)
	length := len(numbers)
	avg := average(length, sum)
	maxNum := maximumNumber(numbers)
	minNum := minimumNumber(numbers)
	even, odd := evenOddNumber(numbers)

	fmt.Println("your input numbers ", numbers)
	fmt.Println("sum of all numbers :", sum)
	fmt.Println("average: ", avg)
	fmt.Println("maximum", maxNum)
	fmt.Println("minimum", minNum)
	fmt.Println("even number :", even)
	fmt.Println("odd numbers:", odd)
}

func average(lenth int, sum int) float64 {

	return float64(sum) / float64(lenth)

	// fmt.Println("total", lenth)
}
func sumAllNumbers(numbers []int) int {
	var sum int
	for _, num := range numbers {
		sum += num
	}
	return sum

}

func maximumNumber(numbers []int) int {
	max := numbers[0]

	for _, num := range numbers {

		if num > max {
			max = num
		}

	}
	return max

}
func minimumNumber(numbers []int) int {

	min := numbers[0]
	for _, num := range numbers {
		if num < min {
			min = num
		}

	}
	return min

}

func evenOddNumber(numbers []int) (int, int) {

	evenCount, oddCount := 0, 0
	for _, num := range numbers {
		if num%2 == 0 {
			evenCount += 1
		} else {
			oddCount += 1
		}
	}
	return evenCount, oddCount

}
