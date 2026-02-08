package methodsdeliv

import (
	"fmt"
	"math/rand"
)

type Mail struct{}

func NewMail() Mail {
	return Mail{}
}

func (m Mail) Deliver(adreess string, usd int) int {
	fmt.Println("Доставка почтой по адресу", adreess, "стоимость доставки ")

	id := rand.Int()
	fmt.Println("Доставка почтой по id:", id)
	return id
}

func (m Mail) Cancel(id int) {
	fmt.Println("Отмена доставки курьером", id)
}
