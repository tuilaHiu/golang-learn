/*
	channel in go is a pipe that a goroutine send data to another goroutine. channel has two actions:
		send: ch <- value
		receive: value:= <-ch
*/
package main

import "fmt"

func main(){
	ch:=make(chan string) //define a channel string
	
	go func(){
		ch <- "Hello from goroutine"   //send data to a channel
	  fmt.Println("fuck u")
	}()

	//msg:= <- ch //receive data from channel ch 
	//fmt.Println(msg)
	fmt.Println("test")
}

