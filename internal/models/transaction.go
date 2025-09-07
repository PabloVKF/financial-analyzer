package models

import (
	"strconv"
	"strings"
	"time"
)

type Transaction struct {
	Date        time.Time
	Amount      float64
	Tag         string
	Ignorer     bool
	Description string
	Account     string
}

// getCSVHeader define o cabeçalho do nosso CSV.
// Manter isso em uma função separada ajuda na organização.
func GetCSVHeader() []string {
	return []string{"Data", "Valor", "Tag", "Ignorar?", "Descrição", "Conta"}
}

// ToCSVRecord é o método que transforma uma instância de Transaction em uma slice de strings.
// Esta é a melhor prática, pois encapsula a lógica de formatação dentro do próprio tipo.
func (t *Transaction) ToCSVRecord() []string {
	amountStr := strconv.FormatFloat(t.Amount, 'f', 2, 64) // 'f' para formato decimal, 2 casas de precisão
	amountPtBr := strings.ReplaceAll(amountStr, ".", ",") // Converte ponto para vírgula para o formato brasileiro
	return []string{
		t.Date.Format("2006-01-02"), // Formato padrão ISO 8601 para data
		amountPtBr, 
		t.Tag,
		strconv.FormatBool(t.Ignorer),
		t.Description,
		t.Account,
	}
}
