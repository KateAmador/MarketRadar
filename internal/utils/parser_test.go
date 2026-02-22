package utils

import (
	"testing"
)

// TestParseMoney valida que la función ParseMoney convierta correctamente distintos formatos de texto a float64.
func TestParseMoney(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected float64
	}{
		{"Formato_Estandar", "$3.00", 3.00},
		{"Con_Separadores_Miles", "$1,500.50", 1500.50},
		{"Sin_Simbolo_Moneda", "100.00", 100.00},
		{"Espacios_Irregulares", " $ 50.00 ", 50.00},
		{"Cadena_Vacia", "", 0.0},
		{"Valor_No_Disponible_Min", "n/a", 0.0},
		{"Guion_Simple", "-", 0.0},
		{"Texto_Null", "null", 0.0},
		{"Texto_Garbage", "texto", 0.0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := ParseMoney(tc.input)
			if got != tc.expected {
				t.Errorf("Falló %s: ParseMoney(%q) = %v; se esperaba %v", tc.name, tc.input, got, tc.expected)
			}
		})
	}
}
