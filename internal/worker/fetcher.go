package worker

import (
	"challenge-stock/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Fetcher encapsula la lógica para descargar datos de la API externa.
type Fetcher struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

// Run inicia la descarga de todas las páginas de datos disponibles.
func (f *Fetcher) Run() ([]models.StockItem, error) {
	if f.Client == nil {
		f.Client = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	var allItems []models.StockItem
	nextPage := ""

	for {
		currentURL := f.BaseURL
		if nextPage != "" {
			currentURL = fmt.Sprintf("%s?next_page=%s", f.BaseURL, nextPage)
		}

		fmt.Printf("Descargando: %s...\n", currentURL)

		items, newNextPage, err := f.fetchPage(currentURL)
		if err != nil {
			return nil, fmt.Errorf("error en paginación (cursor: %s): %w", nextPage, err)
		}

		allItems = append(allItems, items...)

		if newNextPage == "" {
			break
		}

		nextPage = newNextPage
		time.Sleep(200 * time.Millisecond)
	}

	return allItems, nil
}

// fetchPage realiza una petición individual a una página de la API.
func (f *Fetcher) fetchPage(url string) ([]models.StockItem, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("error construyendo request: %w", err)
	}

	req.Header.Set("Authorization", f.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("error de red: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("API retornó error: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	var response models.StockApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, "", fmt.Errorf("error decodificando JSON: %w", err)
	}

	return response.Items, response.NextPage, nil
}
