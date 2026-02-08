package methodsdeliv

import (
	"fmt"
	"math/rand"
)

type Courier struct{}

func NewCourier() Courier {
	return Courier{}
}

func (c Courier) Deliver(adreess string, usd int) int {
	fmt.Println("Доставка курьером по адресу", adreess, "стоимость ддоставки ")

	id := rand.Int()
	fmt.Println("Доставка курьером по id:", id)
	return id
}

func (c Courier) Cancel(id int) {
	fmt.Println("Отмена доставки курьером", id)
}
