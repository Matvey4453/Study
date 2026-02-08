package methods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// пополнение счета на баланс user столкьо сколько он напишет
func ReplenishBalance(w http.ResponseWriter, r *http.Request) {
	var replen struct {
		User   User   `json:"user"`
		Actual Actual `json:"actual"`
	}
	if err := json.NewDecoder(r.Body).Decode(&replen); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !replen.User.Check(w, replen.Actual) {
		return
	}

	replen.User.Print(w, replen.Actual)

	if replen.Actual.Replenish > 0 && replen.Actual.Replenish < 20000 {
		replen.User.Balance += replen.Actual.Replenish
	} else {
		w.Write([]byte("Неправильный ввод суммы которую вы хотите внести или передать"))
		return
	}
	msg1 := "Имя: " + replen.User.Name + "\n"
	msg2 := "ID: " + strconv.Itoa(int(replen.User.ID)) + "\n"

	// Если Balance и Replenish не int, используйте strconv.FormatFloat или другую подходящую функцию
	// Предполагая, что Balance и Replenish - int:
	msg3 := "Баланс: " + strconv.Itoa(replen.User.Balance) + "\n"
	messages := []string{msg1, msg2, msg3}
	for _, msg := range messages {
		w.Write([]byte(msg))
	}

	cheating_history = append(cheating_history, replen.User)

	b, err := json.Marshal(cheating_history)
	if err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}
