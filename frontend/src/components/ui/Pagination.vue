<script setup lang="ts">
import { computed } from 'vue';

// Define las propiedades del componente
const props = defineProps<{
  current: number;
  total: number;
  limit: number;
}>();

// Emite un evento cuando cambia la página
const emit = defineEmits<{
  (e: 'change', page: number): void;
}>();

// Calcula el número total de páginas
const totalPages = computed(() => Math.ceil(props.total / props.limit) || 1);

// Cambia a la página especificada
const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    emit('change', page);
  }
};
</script>

<template>
  <nav class="flex items-center justify-between px-4 py-3 sm:px-6 bg-white border-t border-slate-100 rounded-b-xl" aria-label="Pagination">
    <div class="hidden sm:block">
      <p class="text-sm text-slate-700">
        Mostrando página
        <span class="font-medium">{{ current }}</span>
        de
        <span class="font-medium">{{ totalPages }}</span>
      </p>
    </div>
    <div class="flex flex-1 justify-between sm:justify-end gap-x-3">
      <button
        @click="goToPage(current - 1)"
        :disabled="current <= 1"
        class="relative inline-flex items-center px-4 py-2 text-sm font-semibold text-slate-700 bg-white border border-slate-300 rounded-lg hover:bg-slate-50 focus:z-10 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer transition-all"
        id="pagination-prev"
      >
        Anterior
      </button>
      <button
        @click="goToPage(current + 1)"
        :disabled="current >= totalPages"
        class="relative inline-flex items-center px-4 py-2 text-sm font-semibold text-slate-700 bg-white border border-slate-300 rounded-lg hover:bg-slate-50 focus:z-10 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer transition-all"
        id="pagination-next"
      >
        Siguiente
      </button>
    </div>
  </nav>
</template>
