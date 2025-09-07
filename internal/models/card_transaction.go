package models

import "time"

type CardTransaction struct {
	Date        time.Time
	Description string
	Amount      float64
	Account     string
}

func (ct *CardTransaction) Ignore() bool {
	ignoreDescriptions := []string{
		"Pagamento recebido",
	}

	for _, desc := range ignoreDescriptions {
		if ct.Description == desc {
			return true
		}
	}
	return false
}