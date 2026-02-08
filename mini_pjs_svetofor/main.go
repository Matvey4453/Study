package main

import (
	"fmt"
	"time"
)

func Svetofor(signal chan string) {

	time.Sleep(800 * time.Millisecond)

	fmt.Println("Светофор горит красным")
	signal <- "red"

	select {
	case <-time.After(2 * time.Second):
		signal <- "green"
		fmt.Println("Светофор горит зеленым машины выполняют движение по дороге")
	case <-time.After(4 * time.Second):
		fmt.Println("Светофор выключен")
	}
}

// светофор
func main() {
	signal := make(chan string, 5)
	for i := 0; i < 5; i++ {
		go Svetofor(signal)
	}

	time.Sleep(1 * time.Second)
	for s := 0; s < 5; s++ {
		fmt.Println("Главная программа получила сигнал:", <-signal)
	}
	for s := 0; s < 5; s++ {
		fmt.Println("Главная программа получила сигнал:", <-signal)
	}

}
