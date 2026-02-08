package deliverymetods

type DeliveryMethod interface {
	Deliver(adress string, usd int) int
	Cancel(id int)
}

type DiliveryPricessor struct {
	deliveryInformation map[int]DeliveryInformations
	deliveryPricessor   DeliveryMethod
}

func NewDeliveryProcessor(dm DeliveryMethod) *DiliveryPricessor {
	return &DiliveryPricessor{
		deliveryInformation: make(map[int]DeliveryInformations),
		deliveryPricessor:   dm}
}

// за проведение доставки
func (d *DiliveryPricessor) Deliver(adress string, usd int) int {
	id := d.deliveryPricessor.Deliver(adress, usd)
	info := DeliveryInformations{
		Address:  adress,
		Price:    usd,
		Canceled: false,
	}
	d.deliveryInformation[id] = info
	return id
}

// за отмену доставки
func (d *DiliveryPricessor) Cancel(id int) {
	info, ok := d.deliveryInformation[id]
	if ok {
		d.deliveryPricessor.Cancel(id)
	} else {
		info.Canceled = true
		d.deliveryInformation[id] = info
	}
}

// возвращает информацию о доставке какой то конкретной
func (d *DiliveryPricessor) Info(id int) DeliveryInformations {
	info, ok := d.deliveryInformation[id]
	if ok {
		return info
	} else {
		return DeliveryInformations{}
	}
}

// информация об всех доставках
func (d *DiliveryPricessor) AllInfo() map[int]DeliveryInformations {
	tempMapdelivery := make(map[int]DeliveryInformations, len(d.deliveryInformation))
	for key, val := range d.deliveryInformation {
		tempMapdelivery[key] = val
	}
	return tempMapdelivery
}
