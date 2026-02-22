import { defineStore } from 'pinia';
import { stockService } from '../services/stockService';
import type { StockRating, ApiMeta } from '../types/stock';

// Store para manejar el estado global de las acciones
export const useStockStore = defineStore('stock', {
  state: () => ({
    stocks: [] as StockRating[],
    recommendation: null as StockRating | null,
    meta: {
      page: 1,
      limit: 20,
      count: 0,
      search: '',
    } as ApiMeta,
    isLoading: false,
    error: null as string | null,
  }),

  actions: {
    // Carga stocks paginados y actualiza metadatos
    async fetchStocks(page = 1, search = '') {
      this.isLoading = true;
      this.error = null;
      try {
        const response = await stockService.getStocks(page, this.meta.limit, search);
        this.stocks = response.data;
        this.meta = response.meta;
      } catch (err: any) {
        this.error = 'No se pudieron cargar las acciones.';
        console.error('fetchStocks error:', err);
      } finally {
        this.isLoading = false;
      }
    },

    // Obtiene la recomendación destacada
    async fetchRecommendation() {
      this.isLoading = true;
      try {
        this.recommendation = await stockService.getRecommendation();
      } catch (err: any) {
        console.error('fetchRecommendation error:', err);
      } finally {
        this.isLoading = false;
      }
    },
  },
});
