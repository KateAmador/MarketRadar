<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { useStockStore } from '../stores/stockStore';
import DefaultLayout from '../layouts/DefaultLayout.vue';
import SearchInput from '../components/ui/SearchInput.vue';
import Pagination from '../components/ui/Pagination.vue';
import StockTable from '../components/stocks/StockTable.vue';
import RecommendationCard from '../components/stocks/RecommendationCard.vue';

const stockStore = useStockStore();
const searchQuery = ref('');

// Debounce para la búsqueda (espera 400ms antes de llamar a la API)
let timeout: any;
watch(searchQuery, (newVal) => {
  clearTimeout(timeout);
  timeout = setTimeout(() => {
    stockStore.fetchStocks(1, newVal);
  }, 400);
});

const handlePageChange = (page: number) => {
  stockStore.fetchStocks(page, searchQuery.value);
};

onMounted(() => {
  stockStore.fetchStocks();
  stockStore.fetchRecommendation();
});
</script>

<template>
  <DefaultLayout>
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      
      <!-- Lado Izquierdo: Tabla y Búsqueda -->
      <div class="lg:col-span-2 flex flex-col gap-6">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div>
            <h2 class="text-2xl font-black text-slate-900">Análisis de Mercado</h2>
            <p class="text-sm text-slate-500 font-medium">Explora las últimas calificaciones de Wall Street</p>
          </div>
          <div class="w-full sm:w-80">
            <SearchInput v-model="searchQuery" :isLoading="stockStore.isLoading" />
          </div>
        </div>

        <div class="relative">
          <!-- Alerta de Error -->
          <div v-if="stockStore.error" class="mb-4 p-4 bg-rose-50 border border-rose-100 rounded-xl text-rose-700 text-sm flex items-center gap-3">
             <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
               <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
             </svg>
             {{ stockStore.error }}
          </div>

          <StockTable :stocks="stockStore.stocks" :isLoading="stockStore.isLoading" />
          <Pagination 
            :current="stockStore.meta.page" 
            :total="stockStore.meta.count" 
            :limit="stockStore.meta.limit"
            @change="handlePageChange"
          />
        </div>
      </div>

      <!-- Lado Derecho: Recomendación y Stats -->
      <div class="flex flex-col gap-6">
        <div>
          <h3 class="text-lg font-bold text-slate-900 mb-4">Top Inteligencia</h3>
          <RecommendationCard :stock="stockStore.recommendation" :isLoading="stockStore.isLoading" />
        </div>

        <div class="bg-white border border-slate-200 rounded-2xl p-6 shadow-sm">
          <h3 class="text-sm font-bold text-slate-400 uppercase tracking-widest mb-4">Resumen de Datos</h3>
          <div class="space-y-4">
            <div class="flex justify-between items-center">
              <span class="text-slate-600 font-medium text-sm">Total analizados</span>
              <span class="font-mono font-bold">{{ stockStore.meta.count }}</span>
            </div>
            <div class="flex justify-between items-center">
              <span class="text-slate-600 font-medium text-sm">Vista actual</span>
              <span class="font-mono font-bold">{{ stockStore.stocks.length }}</span>
            </div>
          </div>
        </div>

        <div class="p-6 bg-blue-50 border border-blue-100 rounded-2xl">
          <h4 class="text-blue-900 font-bold mb-2 text-sm">¿Cómo funciona?</h4>
          <p class="text-blue-700 text-xs leading-relaxed">
            Nuestro sistema analiza las calificaciones y los precios objetivo de los principales brokers para detectar oportunidades con el mayor potencial de retorno relativo.
          </p>
        </div>
      </div>

    </div>
  </DefaultLayout>
</template>
