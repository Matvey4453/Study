package miner

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// power - сколько угля добывает в секунлу
func Miner(
	ctx context.Context,
	wg *sync.WaitGroup,
	transferPoint chan<- int,
	mine_id int,
	power int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я шахтер номер:", mine_id, "Мой рабочий день закончен")
			return
		default:
			time.Sleep(1 * time.Second)
			fmt.Println("Шахтер номер:", mine_id, "добыл уголь с силой:", power)

			transferPoint <- power
			fmt.Println("Шахтер номер:", mine_id, "передал уголь")
		}

	}
}

// временная функция которая отвечает за количество работающих шахтеров
func Сount_miner(ctx context.Context, minerCount int) <-chan int {
	coalTransferPoint := make(chan int, minerCount)
	wg := &sync.WaitGroup{}

	for i := 1; i <= minerCount; i++ {
		wg.Add(1)
		go Miner(ctx, wg, coalTransferPoint, i, rand.Intn(100))
	}

	go func() {
		wg.Wait()
		close(coalTransferPoint)
	}()

	return coalTransferPoint
}
