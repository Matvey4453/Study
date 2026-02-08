package main

import (
	"fmt"
	"time"
)

func mine(transferPoint chan int, mine_id int) {
	fmt.Println("Поход в шахту номер", mine_id, "начался")
	time.Sleep(1 * time.Second)
	fmt.Println("Поход в шахту номер", mine_id, "закончился")
	transferPoint <- 10 //возвращаем количество добытого золота
}

func main() {
	gold := 0

	initTime := time.Now()
	mine_len := 100

	transferPoint := make(chan int, mine_len)

	for i := 0; i < mine_len; i++ {
		go mine(transferPoint, i+1)
	}

	for i := 0; i < mine_len; i++ {
		gold += <-transferPoint
	}

	fmt.Println("КОЛ-ВО ДОБЫТОГО УГЛЯ", gold)
	fmt.Println("ПРОШЛО ВРЕМЕНИ", time.Since(initTime))

}
