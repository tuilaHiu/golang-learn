/*
Title: Word Frequency Counter

Problem:
Read one line of text. Count how many times each word appears (case-insensitive).
A “word” is a sequence of letters/digits separated by spaces.
Print each word and its count in alphabetical order.

Requirements:
	Convert to lowercase (strings.ToLower)
	Split by spaces (strings.Fields)
	Use a map[string]int to count
	Collect keys into a slice, sort with sort.Strings, then print.

Example:
Input:
	Go go GO is fun fun

Output:

 fun 2
	go 3
	is 1
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sort"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Input: ")

	line, _ := reader.ReadString('\n')

	// Kết hợp: Trim -> Lower -> Fields
	words := strings.Fields(strings.ToLower(strings.TrimSpace(line)))

	fmt.Println(words)
	freq:= make(map[string]int)
	fmt.Println(freq)
	for _, w:=range words {
		freq[w]++
	}
	fmt.Println(freq)

	//Sort keys
	keys := make([]string, 0, len(freq))
	for k:= range freq {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	
	for _, k := range keys {
		fmt.Printf("%s %d\n",k, freq[k])
	}
}
