package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	str := "Hello, World!"
	b := []byte(str)

	_, err := w.Write(b) //http ответ
	if err != nil {
		fmt.Println("Ошибка во время записи ответа:", err)
	} else {
		fmt.Println("Успешно обработан запрос http")
	}
}

//localhost:9091/default   <-- пример запроса тоесть вызова какой то функции обработчика

func main() {
	http.HandleFunc("/default", handler)

	fmt.Println("Запускаю сервер")

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Произошла ошибка")
	}

	fmt.Println("Завершаю работу сервера")
}
