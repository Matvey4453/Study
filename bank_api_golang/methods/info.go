package methods

type User struct {
	Name    string `json:"name"`
	ID      int64
	Balance int `json:"balance"`
}

// type Score struct{

// }

type TransferUsers struct {
	FromIDUser int64 `json:"fromid"`
	ToIdUser   int64 `json:"toid"`
	Amount     int   `json:"amount"`
}

type Actual struct {
	//добавление в баланс денег
	Replenish int `json:"replenish"`

	//описание покупки
	Discription string `json:"discription"`
	Cheting     int    `json:"cheting"`
}
