package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
)

// localhost:9091/pay обработчи списания
var mtx = sync.Mutex{}
var money = atomic.Int64{}
var bank = atomic.Int64{}

func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err.Error())
		return
	}
	httpRequestBodyStr := string(httpRequestBody)
	paymentAmout, err := strconv.Atoi(httpRequestBodyStr)
	if err != nil {
		fmt.Println("Ошибка конвертации http body", err.Error())
		return
	}

	mtx.Lock()
	defer mtx.Unlock()
	if money.Load() >= int64(paymentAmout) {
		money.Add(-int64(paymentAmout))
		fmt.Println("Списано со счета:", paymentAmout)
		fmt.Println("Ваш счет состовляет:", money.Load())
	} else {
		fmt.Println("Недостаточно средств для списания")
	}

}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка http запроса ", err.Error())
		return
	}
	httpRequestBodyStr := string(httpRequestBody)
	saveAmount, err := strconv.Atoi(httpRequestBodyStr)
	if err != nil {
		fmt.Println("Ошибка конвертации", err.Error())
		return
	}

	mtx.Lock()
	defer mtx.Unlock()
	if money.Load() < int64(saveAmount) {
		fmt.Println("Недостаточно средств для пополнения")
		return
	} else {
		money.Add(-int64(saveAmount))
		bank.Add(+int64(saveAmount))
		fmt.Println("Счет состовляет", money.Load())
		fmt.Println("На счет положено:", saveAmount)
		fmt.Println("Баланс счета:", bank.Load())
	}

}

func main() {
	money.Add(1000)

	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	err := http.ListenAndServe(":9091", nil)

	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err.Error())
	} else {
		fmt.Println("Успешный запуск сервера")
	}
}
