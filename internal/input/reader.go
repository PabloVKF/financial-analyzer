package input

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

func ReadMonthYear() (int, int, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Informe mês e o ano (MM/AAAA): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		slog.Error("error reading input", "error", err)
		return 0, 0, err
	}
	input = strings.TrimSpace(input)
	parts := strings.Split(input, "/")
	if len(parts) != 2 {
		slog.Error("formato inválido, use MM/AAAA", "error", err)
		return 0, 0, err
	}

	month, err1 := strconv.Atoi(parts[0])
	year, err2 := strconv.Atoi(parts[1])

	if err1 != nil || err2 != nil {
		slog.Error("erro ao converter números", "error", err1, "error2", err2)
		return 0, 0, err
	}

	return month, year, nil
}
