package methods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func Сheating(w http.ResponseWriter, r *http.Request) {
	var cheating struct {
		User   User   `json:"user"`
		Actual Actual `json:"actual"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cheating); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !cheating.User.Check(w, cheating.Actual) {
		return
	}

	cheating.User.Print(w, cheating.Actual)

	if cheating.Actual.Cheting > 0 && len(cheating.Actual.Discription) > 0 {
		cheating.User.Balance = cheating.User.Balance - cheating.Actual.Cheting
	} else {
		w.Write([]byte("Ошибка компиляции программы не правильно введены данные"))
		return
	}

	cheating_history = append(cheating_history, cheating.User)

	print, err := json.Marshal(cheating_history)
	if err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(print); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	msg1 := "\n" + "Баланс пользователя: " + strconv.Itoa(cheating.User.Balance) + "\n"
	msg2 := "Покупка: " + cheating.Actual.Discription + "\n"
	msg3 := "Снятие с баланса: " + strconv.Itoa(cheating.Actual.Cheting) + "\n"

	masseges := []string{msg1, msg2, msg3}

	for _, msg := range masseges {
		w.Write([]byte(msg))
	}

}
