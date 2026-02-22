-- Migración: Agregar constraint UNIQUE para prevenir duplicados
-- Fecha: 2026-02-17
-- Descripción: Previene que el worker ETL inserte registros duplicados si se ejecuta múltiples veces

ALTER TABLE stock_ratings 
ADD CONSTRAINT unique_stock_rating 
UNIQUE (ticker, company, target_from, target_to, created_at);
