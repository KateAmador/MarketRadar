# 📈 MarketRadar — Financial Intelligence Platform

Sistema fullstack de análisis bursátil que extrae, normaliza y visualiza calificaciones de acciones de Wall Street. Incluye un algoritmo de recomendación inteligente basado en el potencial de retorno porcentual (Upside %).

---

## 🏗️ Arquitectura

```
┌──────────────┐     ┌──────────────┐     ┌──────────────────┐
│  API Externa │────▶│  cmd/worker  │────▶│   CockroachDB    │
│  (REST)      │     │  (ETL)       │     │ (stock_ratings)  │
└──────────────┘     └──────────────┘     └────────┬─────────┘
                                                    │
                                                    ▼
┌──────────────┐     ┌──────────────┐     ┌──────────────────┐
│   Vue 3 UI   │◀───│   cmd/api    │◀────│   Repository     │
│  (Browser)   │     │   (Gin)      │     │  (SQL Queries)   │
└──────────────┘     └──────────────┘     └──────────────────┘
```

- **Worker ETL**: Proceso batch que consume una API externa paginada (cursor-based), limpia datos monetarios sucios (`"$3.00"` → `3.00`) y persiste transaccionalmente.
- **API REST**: Servidor Gin con endpoints de listado paginado, búsqueda y recomendación algorítmica.
- **Frontend SPA**: Dashboard interactivo con búsqueda en tiempo real (debounce), paginación y card de recomendación.

---

## 🛠️ Tech Stack

| Capa | Tecnología |
|------|-----------|
| Backend | Go 1.24, Gin, lib/pq |
| Base de Datos | CockroachDB (PostgreSQL compatible) |
| Frontend | Vue 3, TypeScript, Pinia, Tailwind CSS v4 |
| Build Tool | Vite |
| Testing | Go testing, httptest |

---

## 📂 Estructura del Proyecto

```
challenge-stock/
├── cmd/
│   ├── api/main.go             # Servidor REST (punto de entrada)
│   └── worker/main.go          # Proceso ETL batch
├── internal/
│   ├── models/stock.go         # DTOs y Entidades de Dominio
│   ├── utils/parser.go         # ParseMoney — normalización de datos
│   ├── utils/parser_test.go    # Unit tests (Table-Driven)
│   ├── worker/fetcher.go       # Extracción con paginación por cursor
│   ├── worker/fetcher_test.go  # Tests con HTTP mock (httptest)
│   ├── database/db.go          # Conexión a CockroachDB
│   ├── database/repository.go  # Repository Pattern (queries SQL)
│   └── database/db_test.go     # Test de integración
├── migrations/                 # Migraciones SQL versionadas
├── frontend/
│   └── src/
│       ├── types/              # Interfaces TS (espejo del backend)
│       ├── services/           # Service Layer (Axios client)
│       ├── stores/             # Pinia state management
│       ├── components/         # Componentes UI y de dominio
│       ├── layouts/            # Layout con slot pattern
│       └── views/              # Páginas
├── .env.example                # Template de variables de entorno
└── go.mod
```

---

## ⚡ Quick Start

### Prerrequisitos

- [Go 1.24+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [CockroachDB](https://www.cockroachlabs.com/docs/stable/install-cockroachdb.html)

### 1. Configurar variables de entorno

```bash
cp .env.example .env
# Editar .env con tus credenciales
```

### 2. Iniciar CockroachDB

```bash
docker run -d --name cockroach -p 26257:26257 cockroachdb/cockroach:latest start-single-node --insecure
```

### 3. Ejecutar migraciones

```bash
docker exec -i cockroach ./cockroach sql --insecure < migrations/000_create_stock_ratings_table.sql
docker exec -i cockroach ./cockroach sql --insecure < migrations/001_add_unique_constraint.sql
```

### 4. Ejecutar el Worker ETL

```bash
go run ./cmd/worker/main.go
```

### 5. Iniciar el servidor API

```bash
go run ./cmd/api/main.go
```

### 6. Iniciar el Frontend

```bash
cd frontend
npm install
npm run dev
```

La aplicación estará disponible en `http://localhost:3000`.

---

## 🔌 API Endpoints

### `GET /stocks`

Listado paginado de calificaciones con búsqueda opcional.

| Parámetro | Tipo | Default | Descripción |
|-----------|------|---------|-------------|
| `page` | int | 1 | Página actual |
| `limit` | int | 20 | Registros por página (máx: 100) |
| `q` | string | — | Búsqueda por ticker o empresa (case-insensitive) |

**Respuesta:**
```json
{
  "data": [
    {
      "ticker": "AAPL",
      "company": "Apple Inc.",
      "brokerage": "Goldman Sachs",
      "action": "target raised by",
      "rating_from": "Buy",
      "rating_to": "Buy",
      "target_from": 150.00,
      "target_to": 180.00,
      "created_at": "2026-02-14T10:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "count": 1542,
    "search": ""
  }
}
```

### `GET /recommendation`

Retorna la acción con mayor potencial de retorno porcentual entre las calificadas como Buy/Strong Buy/Overweight/Outperform.

**Respuesta:** Un objeto `StockRating` o `404` si no hay datos suficientes.

---

## 🧪 Tests

```bash
# Unit tests (parser + fetcher mock)
go test ./internal/utils/ -v
go test ./internal/worker/ -v

# Integration test (requiere CockroachDB activo)
go test ./internal/database/ -v
```

---

## 🧠 Decisiones Técnicas Clave

- **`DECIMAL(12,2)` para precios**: Precisión exacta en cálculos financieros (vs `FLOAT` que introduce errores de redondeo).
- **Índice en `ticker`**: Búsquedas O(log n) en lugar de full table scan.
- **UUID como PK**: Evita hotspots de escritura en CockroachDB distribuido.
- **Dos modelos de datos**: `StockItem` (input sucio) → `StockRating` (dominio limpio) para separar responsabilidades.
- **Transacciones atómicas**: `BeginTx` + `Commit` garantiza consistencia total en inserciones batch.
- **Service Layer en frontend**: Axios desacoplado de componentes y stores para facilitar testing y mantenimiento.

---

## 📄 Licencia

Proyecto desarrollado como challenge técnico.
