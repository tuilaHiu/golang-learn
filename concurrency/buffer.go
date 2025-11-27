/*
	buffer channel: ch:=make(chan Type, capacity)
	unbuffer channel: ch:=make(chan Type)
	diffrences:
		-unbuffer channel requires exact synchronization between sender and received and it has capacity = 0,
			send/receive operation blocks until another goroutine receives/sends 
		-buffer channel can contain a capacity of data
			if buffer is full -> sender blocks
			if buffer is empty -> receiver blocks
	len(): number of data in channel
	cap(): capacity of channel
*/
package main

import (
	"fmt"
)

func main(){
	ch:=make(chan string, 3) //define a buffer channel with capacity 3
	ch <- "hey"
	ch <- "you"
	ch <- "are"
	fmt.Println(cap(ch))
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(len(ch))
	fmt.Println(<-ch)
}
