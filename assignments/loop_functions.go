/*
Title: Sum & Average of N Numbers

Problem:
Read an integer n (1 ≤ n ≤ 10^5), then read n integers. Print:

	1. The sum of the numbers
	2. The average as a float with 2 decimal places

Requirements:
	Implement a function: func Sum(nums []int) int
	Implement a function: func Average(nums []int) float64
	Use a for loop.
	Print average using fmt.Printf("%.2f\n", avg).

Example:
Input:
5
1 2 3 4 5

Output:
15
3.00
*/

package main

import "fmt"

func Sum(nums []int) int {
	sum:=0
	for _,value := range nums{
		sum+=value
	} 
	return sum
}

func Average(nums []int) float64 {
	if len(nums)==0{
		return 0
	}
	return float64(Sum(nums)) / float64(len(nums)) 
}

func main(){
	var n int
	fmt.Scan(&n)
	var nums = make ([]int, n) //Use make to define a slice with n elements
	for i:=0; i<n; i++ {
		fmt.Scan(&nums[i])
	}
	sum:= Sum(nums)
	avg:= Average(nums)
	fmt.Println(sum)
	fmt.Printf("%.2f\n", avg)
}
