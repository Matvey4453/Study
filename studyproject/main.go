package main

import (
	"errors"

	"github.com/k0kubun/pp"
)

type User struct {
	Name     string
	Ballance int
}

func UserPay(u *User, usd int) error {
	balance := u.Ballance - usd
	if balance >= 0 {
		u.Ballance -= usd
		return nil
	}
	return errors.New("Недостаточно средств")
}

func main() {
	user := User{
		Name:     "Ivan",
		Ballance: 100,
	}
	pp.Println("User до покупки:", user)

	payed := UserPay(&user, 200)

	pp.Println("User до покупки:", payed)

}
