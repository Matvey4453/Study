package payments

type PaymentMethod interface {
	Pay(usd int) int
	Cancel(id int)
}

type PaymentProcessor struct {
	paymentsInfo     map[int]PaymentInformations
	paymentProcessor PaymentMethod
}

func NewPaymentProcessor(pm PaymentMethod) *PaymentProcessor {
	return &PaymentProcessor{
		paymentsInfo:     make(map[int]PaymentInformations),
		paymentProcessor: pm}
}

// за проведение оплаты отвечается
func (p *PaymentProcessor) Pay(discription string, usd int) int {

	id := p.paymentProcessor.Pay(usd)
	info := PaymentInformations{
		Discription: discription,
		Usd:         usd,
		Canceled:    false,
	}

	p.paymentsInfo[id] = info
	return id
}

// за отмену оплаты отвечается
func (p *PaymentProcessor) Cancel(id int) {
	info, ok := p.paymentsInfo[id]
	if !ok {
		return
	}
	p.paymentProcessor.Cancel(id)

	info.Canceled = true

	p.paymentsInfo[id] = info
}

// возращает информацию об оплате
func (p *PaymentProcessor) Info(id int) PaymentInformations {
	info, ok := p.paymentsInfo[id]
	if !ok {
		return PaymentInformations{}
	}

	return info

}

// информация об всех оплатах
func (p *PaymentProcessor) AllInfo() map[int]PaymentInformations {
	tempMap := make(map[int]PaymentInformations, len(p.paymentsInfo))

	for k, v := range p.paymentsInfo {
		tempMap[k] = v
	}

	return tempMap
}
