package main

import (
	deliverymetods "testpp/delivery_pjs_go/delivery_metods"
	methodsdeliv "testpp/delivery_pjs_go/methods_deliv"

	"github.com/k0kubun/pp/v3"
)

func main() {
	method := methodsdeliv.NewMail()

	deliveryProccesor := deliverymetods.NewDeliveryProcessor(method)

	id := deliveryProccesor.Deliver("ул. Пушкина, дом Колотушкина", 50)
	deliveryProccesor.Deliver("ул. Ленина, дом 1", 100)
	deliveryProccesor.Deliver("ул. Ленина, дом 5", 400)

	deliveryProccesor.Cancel(id)

	AllInfo := deliveryProccesor.AllInfo()
	pp.Println("все наши доставки:", AllInfo)

	pp.Println(method)
}
