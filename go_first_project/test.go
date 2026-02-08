package main

import (
	"go_first_project/payments"
	"go_first_project/payments/methods"

	"github.com/k0kubun/pp/v3"
)

func main() {
	method := methods.NewCrypto()
	//method := methods.NewPayPal()
	//method := methods.NewCrypto()

	paymentProcessor := payments.NewPaymentProcessor(method)

	id := paymentProcessor.Pay("Покупка книги", 100)
	lm := paymentProcessor.Pay("Покупка машины", 1500)
	paymentProcessor.Pay("Покупка ноутбука", 1500)
	paymentProcessor.Pay("Покупка ноутбука", 1500)
	paymentProcessor.Pay("Покупка ноутбука", 1500)

	paymentProcessor.Cancel(id)
	paymentProcessor.Cancel(lm)

	AllInfo := paymentProcessor.AllInfo()
	Info := paymentProcessor.Info(id)
	pp.Println("Все наши оплаты:", AllInfo)
	pp.Println("Вывод конкретной базы оплаты:", Info)

}

// This is a simple Go program that prints "Hello, World!" to the console.
