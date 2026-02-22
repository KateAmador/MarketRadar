package utils

import (
	"strconv"
	"strings"
)

// ParseMoney convierte un valor monetario en texto a float64, eliminando símbolos y espacios.
func ParseMoney(amount string) (float64, error) {
	clean := strings.TrimSpace(amount)

	if clean == "" || clean == "n/a" || clean == "-" || clean == "null" {
		return 0.0, nil
	}

	clean = strings.ReplaceAll(clean, "$", "")
	clean = strings.ReplaceAll(clean, ",", "")
	clean = strings.ReplaceAll(clean, " ", "")

	value, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0.0, err
	}

	return value, nil
}
