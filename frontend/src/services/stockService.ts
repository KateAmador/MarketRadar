import apiClient from './api';
import type { StockRating, StocksApiResponse } from '../types/stock';

// Servicio para la gestión de datos de acciones
export const stockService = {
  // Obtiene la lista paginada de stocks
  async getStocks(page: number, limit: number, search?: string): Promise<StocksApiResponse> {
    const { data } = await apiClient.get<StocksApiResponse>('/stocks', {
      params: { page, limit, q: search },
    });
    return data;
  },

  // Obtiene la mejor recomendación basada en el algoritmo
  async getRecommendation(): Promise<StockRating | null> {
    try {
      const { data } = await apiClient.get<StockRating>('/recommendation');
      return data;
    } catch (error: any) {
      if (error.response?.status === 404) return null;
      throw error;
    }
  },
};
