package main

import (
	"bank_api_golang/methods"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/repl", methods.ReplenishBalance)
	http.HandleFunc("/cheat", methods.Сheating)
	http.HandleFunc("/transfer", methods.TransferMoney)
	http.HandleFunc("/createus", methods.Creat_User)

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err.Error())
	} else {
		fmt.Println("Успешный запуск сервера")
	}

}
