package worker

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFetcher_Run valida el funcionamiento de la descarga de datos con un servidor mock.
func TestFetcher_Run(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "test-token" {
			t.Errorf("Header Authorization incorrecto. Recibido: %s", r.Header.Get("Authorization"))
		}

		query := r.URL.Query().Get("next_page")
		switch query {
		case "":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{
				"items": [{"ticker": "AAPL", "target_from": "$150.00"}],
				"next_page": "page2"
			}`))
		case "page2":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{
				"items": [{"ticker": "GOOGL", "target_from": "$2800.00"}],
				"next_page": ""
			}`))
		default:
			t.Errorf("Parámetro next_page inesperado: %s", query)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer mockServer.Close()

	fetcher := &Fetcher{
		BaseURL: mockServer.URL,
		Token:   "test-token",
		Client:  mockServer.Client(),
	}

	items, err := fetcher.Run()
	if err != nil {
		t.Fatalf("Fetcher.Run() falló inesperadamente: %v", err)
	}

	expectedCount := 2
	if len(items) != expectedCount {
		t.Errorf("Se esperaban %d items, se recibieron %d", expectedCount, len(items))
	}

	if items[0].Ticker != "AAPL" || items[1].Ticker != "GOOGL" {
		t.Errorf("Los datos recuperados no coinciden con el mock. Recibido: %+v", items)
	}
}

// TestFetcher_ErrorNetwork valida el manejo de errores ante respuestas fallidas del servidor.
func TestFetcher_ErrorNetwork(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer mockServer.Close()

	fetcher := &Fetcher{
		BaseURL: mockServer.URL,
		Token:   "test-token",
	}

	items, err := fetcher.Run()

	if err == nil {
		t.Error("Se esperaba un error del servidor, pero no se recibió ninguno")
	}

	if items != nil {
		t.Error("No se deberían retornar items ante un error crítico")
	}
}
