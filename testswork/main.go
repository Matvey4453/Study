package main

import (
	"context"
	"fmt"
	"time"
)

func orders(ctx context.Context, number_orderst_id int, resualtCh chan string) {
	fmt.Println("Заказ принят номер", number_orderst_id)
	select {
	case <-time.After(100 * time.Millisecond):
		resualtCh <- fmt.Sprintf("Заказ номер %d выполнен", number_orderst_id)
	case <-ctx.Done():
		resualtCh <- fmt.Sprintf("Заказ номер %d отменен: %s", number_orderst_id, ctx.Err())
	}

}

func main() {
	order_chanel := make(chan string, 51)

	// ctx, cancel := contects.WithTimeout(context.Background(), 2*time.Second)
	// defer cancel()
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	for i := 0; i <= 50; i++ {
		go orders(ctx, i, order_chanel)
	}

	for i := 0; i <= 50; i++ {
		select {
		case resualt := <-order_chanel:
			fmt.Println(resualt)
		case <-ctx.Done():
			fmt.Println("Диспетчер остановлен:", ctx.Err())
			return
		}

		// done := false
		// order_chanel <- i
		// go orders(order_chanel, done)
	}

}
