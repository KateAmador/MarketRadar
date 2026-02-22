<script setup lang="ts">
import type { StockRating } from '../../types/stock';
import { formatCurrency, calculateUpside } from '../../utils/formatters';
import StockBadge from './StockBadge.vue';

defineProps<{
  stock: StockRating | null;
  isLoading: boolean;
}>();
</script>

<template>
  <div class="relative overflow-hidden bg-gradient-to-br from-blue-600 to-indigo-700 rounded-2xl p-6 shadow-xl shadow-blue-500/20 text-white">
    <!-- Decoración de fondo -->
    <div class="absolute -right-4 -top-4 opacity-10">
      <svg class="h-32 w-32" fill="currentColor" viewBox="0 0 24 24">
        <path d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
      </svg>
    </div>

    <div v-if="isLoading" class="animate-pulse flex flex-col gap-4">
      <div class="h-4 bg-white/20 rounded w-1/3"></div>
      <div class="h-8 bg-white/20 rounded w-1/2"></div>
      <div class="h-12 bg-white/20 rounded w-full"></div>
    </div>

    <div v-else-if="stock" class="relative z-10">
      <div class="flex items-center justify-between mb-4">
        <span class="text-xs font-bold uppercase tracking-widest text-blue-100">⭐️ Recomendación del Algoritmo</span>
        <StockBadge :rating="stock.rating_to" class="!bg-white/20 !text-white !border-white/30" />
      </div>

      <div class="flex items-end justify-between">
        <div>
          <h2 class="text-3xl font-black">{{ stock.ticker }}</h2>
          <p class="text-blue-100 text-sm font-medium">{{ stock.company }}</p>
        </div>
        <div class="text-right">
          <div class="text-sm text-blue-100">Precio Objetivo</div>
          <div class="text-2xl font-black">{{ formatCurrency(stock.target_to) }}</div>
        </div>
      </div>

      <div class="mt-6 pt-6 border-t border-white/10 flex items-center justify-between">
        <div>
          <span class="text-xs text-blue-100 block mb-1">Máximo Retorno Estimado</span>
          <span class="text-2xl font-black text-emerald-300">
            +{{ calculateUpside(stock.target_from, stock.target_to).toFixed(1) }}%
          </span>
        </div>
        <div class="text-right">
          <span class="text-xs text-blue-100 block mb-1">Analista</span>
          <span class="text-sm font-bold">{{ stock.brokerage }}</span>
        </div>
      </div>
    </div>

    <div v-else class="text-center py-4 text-blue-100">
      <p>Analizando mercados para encontrar la mejor oportunidad...</p>
    </div>
  </div>
</template>
