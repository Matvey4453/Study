package methods

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// вывод на экран replenishBalance пополнение счета
func (u User) Print(w http.ResponseWriter, a Actual) {
	// Преобразуем все значения в строки
	msg1 := "Имя: " + u.Name + "\n"
	msg2 := "ID: " + strconv.Itoa(int(u.ID)) + "\n"

	// Если Balance и Replenish не int, используйте strconv.FormatFloat или другую подходящую функцию
	// Предполагая, что Balance и Replenish - int:
	msg3 := "Баланс: " + strconv.Itoa(u.Balance) + "\n"
	msg4 := "Пополнение на: " + strconv.Itoa(a.Replenish) + "\n" + "\n"

	// Записываем все сообщения
	messages := []string{msg1, msg2, msg3, msg4}

	for i := 0; i < len(messages); i++ {
		w.Write([]byte(messages[i]))
	}
}

func generate12DigitID() int64 {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Int63n(900_000_000_000) + 100_000_000_000 // гарантируем ровно 12 цифр
}

var users = make(map[int64]*User)
var cheating_history = make([]User, 0)

func Creat_User(w http.ResponseWriter, r *http.Request) {
	var newUser User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Некоректный ввод данных"))
		return
	}
	if len(newUser.Name) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода имени"))

		return
	}

	if newUser.ID == 0 {
		newUser.ID = generate12DigitID()
	}

	if newUser.ID < 100_000_000_000 || newUser.ID > 999_999_999_999 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода id: должно быть ровно 12 цифр"))
		return
	}

	if newUser.Balance <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода баланса на карте"))
		return
	}
	users[newUser.ID] = &newUser

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)

}
