/*
	goroutine is a lightweight thread managed by go
	in this example, main goroutine will run first and go fun(){...}() will define a new goroutine and run whenever it is free.
	because i have sleep(1s) so it run right after main ran
	output:"
		Main done
		Hello from goroutine!
	"
*/

package main

import (
	"fmt" 
	//"time" 
)

func main(){
	go func(){
		fmt.Println("Hello from goroutine!")
	}()
	
	fmt.Println("Main done")
	//time.Sleep(time.Second)
}

