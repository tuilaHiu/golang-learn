package main

import (
	"fmt"
	"sync"
)

func main(){
	var wg sync.WaitGroup //define wg as a WaitGroup struct

	wg.Add(1)   //One goroutine need to wait
	
	go func(){
		defer wg.Done()  //Done waiting for this goroutine
		fmt.Println("Hello from goroutine")
	}()

	fmt.Println("Main done")
	wg.Wait() 	//Wait for all goroutines done
}
