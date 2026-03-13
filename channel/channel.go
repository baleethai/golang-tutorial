package main

import (
	"fmt"
	"time"
)

func process1(c chan string, data string) {
	c <- data
}

func main() {
	ch := make(chan string)
	go process1(ch, "Hello")
	fmt.Println(<-ch)
	time.Sleep(time.Second * 5)
}
