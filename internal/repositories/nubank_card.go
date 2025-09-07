package repositories

import (
	"encoding/csv"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PabloVKF/financial-analyzer/internal/models"
)

type NubankCardRepository struct{}

func NewNubankCardRepository() *NubankCardRepository {
	return &NubankCardRepository{}
}

func (r *NubankCardRepository) GetTransactions() ([]models.CardTransaction, error) {
	var transactions []models.CardTransaction
	prefix := "data\\nubank_card_"
	suffix := ".csv"
	filepathPatttern := prefix + "*" + suffix
	files, err := filepath.Glob(filepathPatttern)
	if err != nil {
		slog.Error("Erro ao buscar arquivos", "error", err, "expectedFilles", filepathPatttern)
		return nil, err
	}

	re := regexp.MustCompile(`\s\(\d+\)$`)
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			slog.Error("Erro ao abrir arquivo", "file", file, "error", err)
			return nil, err
		}
		defer f.Close()

		fileName := f.Name()
		fileNameWithoutPrefic := strings.TrimPrefix(fileName, prefix)
		accountNameRaw := strings.TrimSuffix(fileNameWithoutPrefic, suffix)
		accountName := re.ReplaceAllString(accountNameRaw, "")
		if accountName == "" {
			slog.Error("Nome da conta inválido", "file", file)
			return nil, err
		}

		r := csv.NewReader(f)
		records, err := r.ReadAll()
		if err != nil {
			slog.Error("Erro ao ler CSV", "file", file, "error", err)
			return nil, err
		}

		// Check if header follows the expected format with this headers: date,title,amount
		if len(records) < 2 || len(records[0]) < 3 || records[0][0] != "date" || records[0][1] != "title" || records[0][2] != "amount"{
			slog.Error("Formato de CSV inválido", "file", file)
			return nil, err
		}

		for _, record := range records[1:] { 
			date, err := time.Parse("2006-01-02", record[0])
			if err != nil {
				slog.Error("Erro ao converter data", "file", file, "date", record[0], "error", err)
				return nil, err
			}
			amount, err := strconv.ParseFloat(record[2], 64)
			if err != nil {
				slog.Error("Erro ao converter valor", "file", file, "amount", record[2], "error", err)
				return nil, err
			}
			t := models.CardTransaction{
				Date:        date,
				Amount:      -amount,
				Description: record[1],
				Account:     accountName,
			}
			transactions = append(transactions, t)
		}
	}
	return transactions, nil
}
