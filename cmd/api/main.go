package main

import (
	"challenge-stock/internal/database"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// main configura e inicia el servidor HTTP de la API.
func main() {
	_ = godotenv.Load()

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("FATAL: No se pudo conectar a la base de datos: %v", err)
	}
	defer db.Close()

	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	r.GET("/stocks", func(c *gin.Context) {
		handleListStocks(c, db)
	})

	r.GET("/recommendation", func(c *gin.Context) {
		handleGetRecommendation(c, db)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Servidor API ejecutándose en http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("FATAL: Falló el inicio del servidor: %v", err)
	}
}

// handleListStocks devuelve el listado paginado de calificaciones.
func handleListStocks(c *gin.Context, db *sql.DB) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")
	search := c.Query("q")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	stocks, total, err := database.GetStockRatings(db, limit, offset, search)
	if err != nil {
		log.Printf("ERROR DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error Interno del Servidor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stocks,
		"meta": gin.H{
			"page":   page,
			"limit":  limit,
			"count":  total,
			"search": search,
		},
	})
}

// handleGetRecommendation devuelve la acción recomendada por el sistema.
func handleGetRecommendation(c *gin.Context, db *sql.DB) {
	bestStock, err := database.GetBestStock(db)
	if err != nil {
		log.Printf("ERROR RECOMENDACIÓN: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error calculando recomendación"})
		return
	}

	if bestStock == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Datos insuficientes para recomendación"})
		return
	}

	c.JSON(http.StatusOK, bestStock)
}
