package main

import (
	"challenge-stock/internal/database"
	"challenge-stock/internal/models"
	"challenge-stock/internal/worker"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// main coordina el proceso ETL de descarga y guardado de calificaciones.
func main() {
	cfg := loadConfig()

	log.Println("Iniciando proceso de ingestión de datos...")
	items, err := fetchStockData(cfg)
	if err != nil {
		log.Fatalf("FATAL: Falló la descarga de datos: %v", err)
	}
	log.Printf("Extracción completada: %d registros descargados.", len(items))

	if err := saveStockData(items); err != nil {
		log.Fatalf("FATAL: Falló el guardado en base de datos: %v", err)
	}

	log.Println("Proceso de ingestión finalizado exitosamente.")
}

type config struct {
	BaseURL string
	Token   string
}

// loadConfig carga la configuración desde las variables de entorno.
func loadConfig() config {
	_ = godotenv.Load()

	baseURL := os.Getenv("API_URL")
	token := os.Getenv("API_TOKEN")

	if baseURL == "" || token == "" {
		log.Fatal("FATAL: Faltan variables de entorno requeridas (API_URL, API_TOKEN)")
	}

	return config{
		BaseURL: baseURL,
		Token:   token,
	}
}

// fetchStockData utiliza el Fetcher para obtener los datos de la API.
func fetchStockData(cfg config) ([]models.StockItem, error) {
	fetcher := &worker.Fetcher{
		BaseURL: cfg.BaseURL,
		Token:   cfg.Token,
	}

	start := time.Now()
	items, err := fetcher.Run()
	if err != nil {
		return nil, err
	}
	log.Printf("Tiempo de descarga: %v", time.Since(start))

	return items, nil
}

// saveStockData conecta a la base de datos y guarda los registros.
func saveStockData(items []models.StockItem) error {
	db, err := database.Connect()
	if err != nil {
		return fmt.Errorf("error de conexión: %w", err)
	}
	defer db.Close()

	log.Println("Iniciando guardado en CockroachDB...")
	start := time.Now()

	if err := database.SaveRatings(db, items); err != nil {
		return err
	}

	log.Printf("Tiempo de guardado: %v", time.Since(start))
	return nil
}
