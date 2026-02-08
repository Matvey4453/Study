package main

import (
	"fmt"
	"sync"
)

func pochta(text string, wg *sync.WaitGroup) {

	defer wg.Done()

	for i := 0; i < 3; i++ {
		fmt.Println("Я почтальен я отнес газету", text, "столько раз:", i)
	}

}

func main() {
	wg := &sync.WaitGroup{}

	wg.Add(1)
	go pochta("новости", wg)

	wg.Add(1)
	go pochta("игры", wg)

	wg.Add(1)
	go pochta("стратегии", wg)

	wg.Wait()
}
