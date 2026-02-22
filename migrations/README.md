# Migraciones de Base de Datos

Este directorio contiene todas las migraciones SQL en orden cronológico para CockroachDB.

## Convención de Nombres

```
<número>_<descripción_breve>.sql
```

- **Número**: Prefijo de 3 dígitos (000, 001, 002...) que indica el orden de ejecución
- **Descripción**: Snake_case describiendo el cambio

## Migraciones Disponibles

| Archivo | Descripción | Estado |
|---------|-------------|--------|
| `000_create_stock_ratings_table.sql` | Crea la tabla principal `stock_ratings` con índices | ✅ Base |
| `001_add_unique_constraint.sql` | Agrega constraint UNIQUE para prevenir duplicados | ✅ Aplicada |

## Aplicar Migraciones

### Instalación Inicial (Desde Cero)

Ejecuta todas las migraciones en orden:

```bash
# Migración 000: Crear tabla
docker exec -it cockroachdb cockroach sql --insecure -e "$(cat migrations/000_create_stock_ratings_table.sql)"

# Migración 001: Agregar constraint UNIQUE
docker exec -it cockroachdb cockroach sql --insecure -e "$(cat migrations/001_add_unique_constraint.sql)"
```

### Verificar Estado de la Tabla

```bash
docker exec -it cockroachdb cockroach sql --insecure -e "SHOW CREATE TABLE stock_ratings;"
```

## Crear Nueva Migración

1. Crea un archivo con el siguiente número secuencial
2. Escribe SQL idempotente (usa `IF NOT EXISTS`, `IF EXISTS`, etc.)
3. Documenta el propósito en comentarios
4. Prueba en entorno local antes de aplicar en producción

## Rollback

Para revertir la última migración, crea una migración de rollback:

```sql
-- Ejemplo: 002_rollback_unique_constraint.sql
ALTER TABLE stock_ratings DROP CONSTRAINT IF EXISTS unique_stock_rating;
```

## Notas Importantes

- ⚠️ **Nunca modifiques una migración ya aplicada** - Crea una nueva migración para cambios adicionales
- ✅ Las migraciones deben ser **idempotentes** (ejecutables múltiples veces sin errores)
- 📝 Documenta el propósito de cada migración en comentarios SQL
- 🔒 Haz backup antes de aplicar migraciones en producción
