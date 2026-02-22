-- Migración: Crear tabla stock_ratings
-- Fecha: 2026-02-17
-- Descripción: Tabla principal para almacenar ratings de acciones con precios objetivo

CREATE TABLE IF NOT EXISTS stock_ratings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticker      VARCHAR(10) NOT NULL,
    company     VARCHAR(255) NOT NULL,
    brokerage   VARCHAR(255),
    action_type VARCHAR(100),
    rating_from VARCHAR(50),
    rating_to   VARCHAR(50),
    target_from DECIMAL(12, 2),
    target_to   DECIMAL(12, 2),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT current_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_ticker ON stock_ratings(ticker);
