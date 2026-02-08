package methodsdeliv

import (
	"fmt"
	"math/rand"
)

type Self_collection struct{}

func NewSelf_collection() Self_collection {
	return Self_collection{}
}

func (s Self_collection) Deliver(adreess string, usd int) int {
	fmt.Println("Самовывоз по адресу", adreess, "стоимость доставки ")

	id := rand.Int()
	fmt.Println("Самовывоз по id:", id)
	return id
}

func (s Self_collection) Cancel(id int) {
	fmt.Println("Отмена доставки курьером", id)
}
