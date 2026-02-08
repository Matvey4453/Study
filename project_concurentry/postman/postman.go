package postman

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Postman(
	wg *sync.WaitGroup,
	ctx context.Context,
	transferPostman chan<- string,
	mail string,
	postman_id int) {
	for {
		fmt.Println("Почтальйон номер", postman_id, "пошел доставлять почту", mail)
		select {
		case <-ctx.Done():
			fmt.Println("Я почтально номер:", postman_id, "Мой рабочий день закончился")
			return
		default:
			time.Sleep(1 * time.Second)

			fmt.Println("Почтальйон номер", postman_id, "даставил успешно почту", mail)
		}
	}

}

func Count_postman(
	ctx context.Context,
	postmanCout int) <-chan string {
	mail := make(chan string, postmanCout)
	wg := &sync.WaitGroup{}

	for i := 1; i <= postmanCout; i++ {
		wg.Add(1)
		go Postman(wg, ctx, mail, postmanmail(i), i)
	}

	go func() {
		wg.Wait()
		close(mail)
	}()

	return mail
}

func postmanmail(postnumber int) string {
	ptm := map[int]string{
		1: "письмо от друга",
		2: "письмо от мамы",
		3: "письмо от начальника",
		4: "письмо от жены",
		5: "письмо от любовницы",
	}

	mail, ok := ptm[postnumber]

	if !ok {
		return "письмо не найдено разносим лотерею"
	}

	return mail
}
