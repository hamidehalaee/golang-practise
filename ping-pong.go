package main

import "fmt"


func main() {
	ch := make(chan string)

	go func(){
		fmt.Println(<-ch)
		ch <- "pong"
	}()

	ch <- "ping"
	fmt.Println(<-ch)
}