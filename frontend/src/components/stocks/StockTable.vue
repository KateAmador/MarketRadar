<script setup lang="ts">
import type { StockRating } from '../../types/stock';
import { formatCurrency, formatDate, calculateUpside } from '../../utils/formatters';
import StockBadge from './StockBadge.vue';

defineProps<{
  stocks: StockRating[];
  isLoading: boolean;
}>();
</script>

<template>
  <div class="overflow-hidden bg-white border border-slate-200 rounded-xl shadow-sm">
    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead class="bg-slate-50/50">
          <tr>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500">Ticker</th>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500">Empresa</th>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500">Rating</th>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500 text-right">Target</th>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500 text-right">Potencial</th>
            <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-500 text-right">Fecha</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <template v-if="isLoading">
            <tr v-for="i in 5" :key="i" class="animate-pulse">
              <td v-for="j in 6" :key="j" class="px-6 py-4">
                <div class="h-4 bg-slate-100 rounded w-full"></div>
              </td>
            </tr>
          </template>
          <template v-else-if="stocks.length > 0">
            <tr v-for="stock in stocks" :key="stock.ticker + stock.created_at" class="hover:bg-slate-50/80 transition-colors group">
              <td class="px-6 py-4">
                <span class="font-mono font-bold text-blue-600 bg-blue-50 px-2 py-1 rounded text-sm">{{ stock.ticker }}</span>
              </td>
              <td class="px-6 py-4">
                <div class="text-sm font-semibold text-slate-900">{{ stock.company }}</div>
                <div class="text-xs text-slate-500">{{ stock.brokerage }}</div>
              </td>
              <td class="px-6 py-4">
                <StockBadge :rating="stock.rating_to" />
              </td>
              <td class="px-6 py-4 text-right">
                <div class="text-sm font-medium text-slate-900">{{ formatCurrency(stock.target_to) }}</div>
                <div class="text-xs text-slate-400 line-through">{{ formatCurrency(stock.target_from) }}</div>
              </td>
              <td class="px-6 py-4 text-right">
                <span 
                  class="text-sm font-bold"
                  :class="calculateUpside(stock.target_from, stock.target_to) >= 0 ? 'text-emerald-600' : 'text-rose-600'"
                >
                  {{ calculateUpside(stock.target_from, stock.target_to).toFixed(1) }}%
                </span>
              </td>
              <td class="px-6 py-4 text-right text-sm text-slate-500 italic">
                {{ formatDate(stock.created_at) }}
              </td>
            </tr>
          </template>
          <tr v-else>
            <td colspan="6" class="px-6 py-12 text-center text-slate-500">
              No se encontraron resultados para tu búsqueda.
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
