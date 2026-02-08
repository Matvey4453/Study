package methodsdeliv

import (
	"fmt"
	"math/rand"
)

type Drones struct{}

func NewDrones() Drones {
	return Drones{}
}

func (d Drones) Deliver(adreess string, usd int) int {
	fmt.Println("Доставка дронами по адресу", adreess, "стоимость доставки ")

	id := rand.Int()
	fmt.Println("Доставка дронами по id:", id)
	return id
}

func (d Drones) Cancel(id int) {
	fmt.Println("Отмена доставки курьером", id)
}
