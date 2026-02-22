// Entidad de calificación de acción (espejo del backend)
export interface StockRating {
  ticker: string;
  company: string;
  brokerage: string;
  action: string;
  rating_from: string;
  rating_to: string;
  target_from: number;
  target_to: number;
  created_at: string;
}

// Metadatos de paginación y búsqueda
export interface ApiMeta {
  page: number;
  limit: number;
  count: number;
  search: string;
}

// Estructura de respuesta para el listado de stocks
export interface StocksApiResponse {
  data: StockRating[];
  meta: ApiMeta;
}
