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

type NubankAccountRepository struct{}

func NewNubankAccountRepository() *NubankAccountRepository {
	return &NubankAccountRepository{}
}

func (r *NubankAccountRepository) GetTransactions() ([]models.AccountTransaction, error) {
var transactions []models.AccountTransaction
	prefix := filepath.Join("data", "nubank_account_")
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
		header := records[0]
		if header[0] != "Data" || header[1] != "Valor" || header[2] != "Identificador"  || header[3] != "Descrição" {
			slog.Error("Formato de CSV inválido", "file", file)
			return nil, err
		}
		// If there are no records, return an empty slice
		if len(records) < 2 {
			return []models.AccountTransaction{}, nil	
		}

		for _, record := range records[1:] { 
			date, err := time.Parse("02/01/2006", record[0])
			if err != nil {
				slog.Error("Erro ao converter data", "file", file, "date", record[0], "error", err)
				return nil, err
			}
			amount, err := strconv.ParseFloat(record[1], 64)
			if err != nil {
				slog.Error("Erro ao converter valor", "file", file, "amount", record[1], "error", err)
				return nil, err
			}
			t := models.AccountTransaction{
				Date:        date,
				Amount:      amount,
				Identifier:  record[2],
				Description: record[3],
				Account:     accountName,
			}
			transactions = append(transactions, t)
		}
	}
	return transactions, nil
}