<script setup lang="ts">

// Define las propiedades del componente
defineProps<{
  modelValue: string;
  placeholder?: string;
  isLoading?: boolean;
}>();

// Emite un evento cuando cambia el valor del input
defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();
</script>

<template>
  <div class="relative group">
    <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
      <svg 
        class="h-5 w-5 text-slate-400 group-focus-within:text-blue-500 transition-colors duration-200" 
        xmlns="http://www.w3.org/2000/svg" 
        fill="none" 
        viewBox="0 0 24 24" 
        stroke="currentColor"
      >
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
      </svg>
    </div>
    <input
      type="text"
      :value="modelValue"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
      class="block w-full pl-11 pr-4 py-3 bg-white border border-slate-200 rounded-xl leading-5 
             placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 
             sm:text-sm transition-all duration-200 shadow-sm hover:border-slate-300"
      :placeholder="placeholder || 'Buscar por ticker o empresa...'"
      id="search-input"
    />
    <div v-if="isLoading" class="absolute inset-y-0 right-0 pr-4 flex items-center">
      <div class="animate-spin h-4 w-4 border-2 border-blue-500 border-t-transparent rounded-full"></div>
    </div>
  </div>
</template>
