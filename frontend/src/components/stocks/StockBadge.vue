<script setup lang="ts">
import { computed } from 'vue';

// Define las propiedades del componente
const props = defineProps<{
  rating: string;
}>();

// Calcula las clases CSS para el badge basado en el rating
const ratingClasses = computed(() => {
  const r = props.rating.toLowerCase();
  if (r.includes('buy') || r.includes('outperform') || r.includes('overweight')) {
    return 'bg-emerald-50 text-emerald-700 border-emerald-100 ring-emerald-500/20';
  }
  if (r.includes('sell') || r.includes('underperform') || r.includes('underweight')) {
    return 'bg-rose-50 text-rose-700 border-rose-100 ring-rose-500/20';
  }
  return 'bg-slate-50 text-slate-600 border-slate-100 ring-slate-500/20';
});
</script>

<template>
  <span 
    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold border ring-1 ring-inset"
    :class="ratingClasses"
  >
    <span class="h-1.5 w-1.5 rounded-full mr-1.5" :class="rating.toLowerCase().includes('buy') ? 'bg-emerald-500' : 'bg-slate-400'"></span>
    {{ rating }}
  </span>
</template>
