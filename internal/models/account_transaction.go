package models

import "time"

type AccountTransaction struct {
	Date        time.Time
	Amount      float64
	Identifier  string
	Description string
	Account     string
}


func (at *AccountTransaction) Ignore() bool {
	ignoreDescriptions := []string{
		"Aplicação RDB",
		"Resgate RDB",
		"Transferência enviada pelo Pix - Milla Bittencourt Andrade - •••.413.269-•• - NU PAGAMENTOS - IP (0260) Agência: 1 Conta: 31549276-7",
		"Transferência Recebida - Pablo Von Knoblauch Fontão - •••.788.829-•• - NU PAGAMENTOS - IP (0260) Agência: 1 Conta: 51230634-0",
		"Pagamento de fatura",
	}

	for _, desc := range ignoreDescriptions {
		if at.Description == desc {
			return true
		}
	}
	return false
}
