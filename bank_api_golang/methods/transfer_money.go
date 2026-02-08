package methods

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func TransferMoney(w http.ResponseWriter, r *http.Request) {
	var transfer TransferUsers
	if err := json.NewDecoder(r.Body).Decode(&transfer); err != nil {
		fmt.Println(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Некоректный ввод данных"))
		return
	}

	fromAkk, ok := users[transfer.FromIDUser]
	if !ok {
		w.Write([]byte("Счёт отправителя не найден"))
		return
	}

	toAkk, ok := users[transfer.ToIdUser]
	if !ok {
		w.Write([]byte("Счёт получателя не найден"))
		return
	}

	if transfer.Amount <= 0 {
		w.Write([]byte("Сумма не коректная"))
		return
	}

	if fromAkk.Balance < transfer.Amount {
		w.Write([]byte("Сумма отправителя меньше той суммы которую он хочет отправить"))
		return
	}

	users[transfer.FromIDUser].Balance -= transfer.Amount
	users[transfer.ToIdUser].Balance += transfer.Amount

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "success",
		"amount":    transfer.Amount,
		"from_user": fromAkk,
		"to_user":   toAkk,
	})

}
