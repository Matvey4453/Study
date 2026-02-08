package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// localhost:9091/pay обработчи списания

// http ответ
var money = 1000
var bank = 0

func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		fmt.Println("Ошибка запуска сервера:", err.Error())
		w.Write([]byte("Ошибка запуска сервера"))
		return
	}
	httpRequestBodyStr := strings.TrimSpace(string(httpRequestBody))
	paymentAmout, err := strconv.Atoi(httpRequestBodyStr)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Ошибка конвертации http body", err.Error())
		w.Write([]byte("Ошибка конвертации http body __"))
		return
	}

	if money >= paymentAmout {
		money -= paymentAmout
		fmt.Println("Списано со счета:", paymentAmout)
		msg := "Списано со счета: " + strconv.Itoa(paymentAmout) + "\n"
		w.Write([]byte(msg))
		fmt.Println("Ваш счет состовляет:", money)
		msg_shet := "Ваш счет состовляет" + strconv.Itoa(money) + "\n"
		w.Write([]byte(msg_shet))
	} else {
		fmt.Println("Недостаточно средств для списания")
		w.Write([]byte("Недостаточно средст для списания"))
	}

}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Ошибка http запроса ", err.Error())
		w.Write([]byte("Ошибка http запроса "))
		return
	}
	httpRequestBodyStr := string(httpRequestBody)
	saveAmount, err := strconv.Atoi(httpRequestBodyStr)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Ошибка конвертации", err.Error())
		w.Write([]byte("Ошибка конвертации"))
		return
	}

	if money < saveAmount {
		fmt.Println("Недостаточно средств для пополнения")
		w.Write([]byte("Недостаточно средств для пополнения"))
		return
	} else {
		money -= saveAmount
		bank += saveAmount
		fmt.Println("Счет состовляет", money)
		msg := "Ваш счет состовляет" + strconv.Itoa(money) + "\n"
		w.Write([]byte(msg))
		fmt.Println("На счет положено:", saveAmount)
		msg_2 := "На счет положено:" + strconv.Itoa(saveAmount) + "\n"
		w.Write([]byte(msg_2))
		fmt.Println("Баланс счета:", bank)
		msg_3 := "Баланс счета: " + strconv.Itoa(bank) + "\n"
		w.Write([]byte(msg_3))

	}

}

func main() {

	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	err := http.ListenAndServe(":9091", nil)

	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err.Error())
	} else {
		fmt.Println("Успешный запуск сервера")
	}
}
