package service

import (
	"fmt"
	"log/slog"

	"github.com/PabloVKF/financial-analyzer/internal/models"
	"github.com/PabloVKF/financial-analyzer/internal/repositories"
)

type TransactionsService struct {
	cardRepository    *repositories.NubankCardRepository
	accountRepository *repositories.NubankAccountRepository
}

func NewTransactionsService(
	cardRepository *repositories.NubankCardRepository,
	accountRepository *repositories.NubankAccountRepository,
) *TransactionsService {
	return &TransactionsService{
		cardRepository:    cardRepository,
		accountRepository: accountRepository,
	}
}

func (s *TransactionsService) GetTransactionsByYearMonth(year int, month int) ([]models.Transaction, error) {
	var transactions []models.Transaction

	cardTransactions, err := s.cardRepository.GetTransactions()
	if err != nil {
		slog.Error("Erro ao buscar transações do cartão", "error", err)
		return nil, err
	}
	for _, ct := range cardTransactions {
		if ct.Date.Year() != year || int(ct.Date.Month()) != month {
			continue
		}

		transactions = append(transactions, models.Transaction{
			Date:        ct.Date,
			Amount:      ct.Amount,
			Description: ct.Description,
			Account:     ct.Account,
			Ignorer: ct.Ignore(),
		})
	}

	accountTransactions, err := s.accountRepository.GetTransactions()
	if err != nil {
		slog.Error("Erro ao buscar transações da conta", "error", err)
		return nil, err
	}
	for _, at := range accountTransactions {
		transactions = append(transactions, models.Transaction{
			Date:        at.Date,
			Amount:      at.Amount,
			Description: at.Description,
			Account:     at.Account,
			Ignorer: at.Ignore(),
		})
	}

	fmt.Println("Transações encontradas:", len(transactions))
	var transactionsOfTheMonth []models.Transaction
	for _, transaction := range transactions {
		if transaction.Date.Year() != year || int(transaction.Date.Month()) != month {
			continue
		}
		transactionsOfTheMonth = append(transactionsOfTheMonth, transaction)
		fmt.Printf("Data: %s, Descrição: %s, Valor: %.2f, Conta: %s\n",
			transaction.Date, transaction.Description, transaction.Amount, transaction.Account)
	}
	return transactionsOfTheMonth, nil
}
