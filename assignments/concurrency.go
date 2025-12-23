/*
Concurrency Basics (Goroutines + Channels) (Intermediate)

Title: Concurrent URL Fetch Simulator (Worker Pool)

Problem:
You are given n “tasks”. Each task is a string (e.g., a URL). You will simulate fetching by sleeping for a random time and returning a result string.

Build a worker pool:
	Start k worker goroutines.
	Each worker reads tasks from a jobs channel.
	Each completed job sends a result to a results channel.
	Main goroutine collects and prints all results.

Input:
	First line: n k
	Next n lines: task strings

Output:
	Print n lines, each:
	DONE <task> <ms>
(order can be different due to concurrency)

Requirements:
	Use time.Sleep
	Use math/rand to simulate latency (e.g., 50–300ms)
	Close channels correctly:
	Close jobs after sending all tasks
	Workers exit when jobs is closed
	Collect exactly n results in main
	Extra (optional):
		Add a timeout per task using context.WithTimeout or time.After.
*/
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func worker(id int, jobs <- chan string, results chan<-string){
	for task :=range jobs{
		ms :=rand.Intn(251) + 50 //generate a random from 50 to 300
		time.Sleep(time.Duration(ms) * time.Millisecond)

		results <- fmt.Sprintf("Done %s %dms", task, ms)
	}
}

func main(){
	var n, k int
	if _, err:=fmt.Scan(&n, &k); err != nil { //fmt.Scan returns: 1. number of readable items, 2. errors if exists
		return
	}
  //receive n tasks strings
	tasks := make([]string, n)
	for i:=0; i<n; i++{
		fmt.Scan(&tasks[i])
	}
	//create 2 channels
	jobs := make(chan string, n)
	results := make(chan string, n)

	for w:=1; w<=k; w++{
		go worker(w, jobs, results)
	}

	for _, t:= range tasks{
		jobs <- t
	}

	close(jobs)

	for i:=0; i<n; i++{
		fmt.Println(<-results)
	}
}

