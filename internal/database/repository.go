package database

import (
	"challenge-stock/internal/models"
	"challenge-stock/internal/utils"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SaveRatings almacena un conjunto de calificaciones en la base de datos de forma transaccional.
func SaveRatings(db *sql.DB, items []models.StockItem) error {
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO stock_ratings (
			ticker, company, brokerage, action_type, 
			rating_from, rating_to, target_from, target_to, 
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (ticker, company, target_from, target_to, created_at) DO NOTHING;
	`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("error preparando sentencia SQL: %w", err)
	}
	defer stmt.Close()

	for _, item := range items {
		targetFromClean, _ := utils.ParseMoney(item.TargetFrom)
		targetToClean, _ := utils.ParseMoney(item.TargetTo)

		_, err := stmt.Exec(
			item.Ticker,
			item.Company,
			item.Brokerage,
			item.Action,
			item.RatingFrom,
			item.RatingTo,
			targetFromClean,
			targetToClean,
			item.Time,
		)

		if err != nil {
			return fmt.Errorf("error insertando ticker %s: %w", item.Ticker, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error confirmando transacción: %w", err)
	}

	return nil
}

// GetStockRatings obtiene una lista paginada de calificaciones, permitiendo filtrar por búsqueda.
func GetStockRatings(db *sql.DB, limit, offset int, search string) ([]models.StockRating, int, error) {
	var rows *sql.Rows
	var err error
	var total int

	baseQuery := `SELECT ticker, company, brokerage, action_type, rating_from, rating_to, target_from, target_to, created_at FROM stock_ratings`
	countQuery := `SELECT COUNT(*) FROM stock_ratings`

	if search == "" {
		err = db.QueryRow(countQuery).Scan(&total)
		if err != nil {
			return nil, 0, fmt.Errorf("error contando stocks: %w", err)
		}

		query := baseQuery + ` ORDER BY created_at DESC LIMIT $1 OFFSET $2;`
		rows, err = db.Query(query, limit, offset)
	} else {
		searchTerm := "%" + search + "%"

		err = db.QueryRow(countQuery+" WHERE ticker ILIKE $1 OR company ILIKE $1", searchTerm).Scan(&total)
		if err != nil {
			return nil, 0, fmt.Errorf("error contando stocks filtrados: %w", err)
		}

		query := baseQuery + `
			WHERE ticker ILIKE $3 OR company ILIKE $3
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2;
		`
		rows, err = db.Query(query, limit, offset, searchTerm)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("error ejecutando consulta de stocks: %w", err)
	}
	defer rows.Close()

	var results []models.StockRating
	for rows.Next() {
		var r models.StockRating
		err := rows.Scan(
			&r.Ticker, &r.Company, &r.Brokerage, &r.Action,
			&r.RatingFrom, &r.RatingTo, &r.TargetFrom, &r.TargetTo, &r.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error escaneando fila: %w", err)
		}
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterando filas: %w", err)
	}

	if results == nil {
		results = []models.StockRating{}
	}

	return results, total, nil
}

// GetBestStock selecciona la mejor calificación basada en el mayor potencial de crecimiento.
func GetBestStock(db *sql.DB) (*models.StockRating, error) {
	query := `
		SELECT ticker, company, brokerage, action_type, rating_from, rating_to, target_from, target_to, created_at
		FROM stock_ratings
		WHERE rating_to IN ('Buy', 'Strong Buy', 'Overweight', 'Outperform')
		  AND target_from > 0
		ORDER BY ((target_to - target_from) / target_from) DESC
		LIMIT 1;
	`

	row := db.QueryRow(query)

	var r models.StockRating
	err := row.Scan(
		&r.Ticker, &r.Company, &r.Brokerage, &r.Action,
		&r.RatingFrom, &r.RatingTo, &r.TargetFrom, &r.TargetTo, &r.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error consultando mejor recomendación: %w", err)
	}

	return &r, nil
}
