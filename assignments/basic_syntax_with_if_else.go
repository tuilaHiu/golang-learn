/*
Basic I/O + Variables + Conditionals (Beginner)
Title: Grade Classifier (Pass/Fail + Letter Grade)

Problem:
Write a Go program that reads one integer score (0–100) from standard input and prints:

"Invalid" if the score is outside 0..100

Otherwise print:

"Pass" if score >= 50, else "Fail"

And on the next line print the letter grade:

A: 90–100
B: 80–89
C: 70–79
D: 60–69
E: 50–59
F: 0–49

Requirements:
Use fmt.Scan or bufio.NewReader(os.Stdin) (your choice).
Use if / else if / else.
Output must match exactly the required strings.

Example:
Input: 85
Output:

Pass
B
*/ 

package main

import "fmt"

func main(){
	var i int
	fmt.Scan(&i)   //syntax for fmt.Scan(&Variables)
	fmt.Println("YOU ENTERED: ",i)
  if i < 0 || i > 100{
		fmt.Println("Invalid")
		return
	} else if i>=0 && i<=49{
			fmt.Println("Fail")
			fmt.Println("F")
	} else {
			fmt.Println("Pass")
			if i>=50 && i<=59{
				fmt.Println("E")
			} else if i>=60 && i<=69{
					fmt.Println("D")
			} else if i>=70 && i<=79{
					fmt.Println("C")
			} else if i>=80 && i<=89{
					fmt.Println("B")
			}
	}
}	
