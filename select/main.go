package main

import (
	"fmt"
	"strconv"
)

func main() {
	intCh := make(chan int)
	stringCh := make(chan string)

	go func() {
		for i := 0; i < 5; i++ {
			intCh <- i
		}
	}()

	go func() {
		for i := 0; i < 5; i++ {
			stringCh <- "hi" + strconv.Itoa(i)
		}
	}()

	for i := 0; i < 10; i++ {
		select {
		case number := <-intCh:
			fmt.Println("intCh:", number)
		case text := <-stringCh:
			fmt.Println("stringCh:", text)
		}

	}

}
