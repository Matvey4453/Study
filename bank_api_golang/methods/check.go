package methods

import (
	"net/http"
)

func (u *User) Check(w http.ResponseWriter, a Actual) bool {
	if len(u.Name) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода имени"))

		return false
	}

	if u.ID == 0 {
		u.ID = generate12DigitID()
	}

	if u.ID < 100_000_000_000 || u.ID > 999_999_999_999 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода id: должно быть ровно 12 цифр"))
		return false
	}

	if u.Balance <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода баланса на карте"))
		return false
	}

	if a.Replenish < 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ошибка ввода баланса на карте"))
		return false
	}

	u.ID = generate12DigitID()

	return true
}
