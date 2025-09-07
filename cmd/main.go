package main

import (
	"encoding/csv"
	"log/slog"
	"os"

	"github.com/PabloVKF/financial-analyzer/internal/models"
	"github.com/PabloVKF/financial-analyzer/internal/repositories"
	"github.com/PabloVKF/financial-analyzer/internal/service"
)

func main() {
	cardRepository := repositories.NewNubankCardRepository()
	accountRepository := repositories.NewNubankAccountRepository()
	service := service.NewTransactionsService(cardRepository, accountRepository)
	transactions, err := service.GetTransactionsByYearMonth(2025, 7)
	if err != nil {
		slog.Error("Erro ao obter transações", "error", err)
		return
	}

	file, err := os.Create("outputs/transacoes.csv")
	if err != nil {
		slog.Error("Erro ao criar arquivo CSV", "error", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(models.GetCSVHeader()); err != nil {
		slog.Error("Erro ao escrever cabeçalho no CSV", "error", err)
		return
	}

	for _, tx := range transactions {
		record := tx.ToCSVRecord()
		if err := writer.Write(record); err != nil {
			slog.Error("Erro ao escrever registro no CSV", "record", record, "error", err)
			return
		}
	}

	slog.Info("Arquivo CSV gerado com sucesso em outputs/transacoes.csv", "num_transacoes", len(transactions))
}
