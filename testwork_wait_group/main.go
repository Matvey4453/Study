package main

import (
	"fmt"
	"sync"
)

func orders(number_orderst_id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Заказ принят номер", number_orderst_id)

	fmt.Println("Заказ номер", number_orderst_id, "сделан")
}

func main() {
	wg := &sync.WaitGroup{}

	for i := 0; i <= 5; i++ {
		wg.Add(1)
		go orders(i, wg)
	}
	wg.Wait()

}
