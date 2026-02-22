<script setup lang="ts">
// Layout principal que define la estructura visual de la aplicación.
</script>

<template>
  <div class="min-h-screen bg-slate-50 flex flex-col font-sans text-slate-900">
    <!-- Navbar Premium -->
    <header class="bg-white border-b border-slate-200 sticky top-0 z-50 shadow-sm">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16 items-center">
          <div class="flex items-center gap-2 group cursor-pointer">
            <div class="bg-blue-600 p-2 rounded-lg group-hover:bg-blue-700 transition-colors shadow-lg shadow-blue-500/30">
              <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
              </svg>
            </div>
            <div>
              <h1 class="text-xl font-black tracking-tight text-slate-900">MARKET<span class="text-blue-600">RADAR</span></h1>
              <p class="text-[10px] uppercase tracking-widest font-bold text-slate-400 -mt-1">Financial Intelligence</p>
            </div>
          </div>

          <!-- <nav class="hidden md:flex items-center gap-6">
            <a href="#" class="text-sm font-semibold text-blue-600 border-b-2 border-blue-600 py-5">Dashboard</a>
            <a href="#" class="text-sm font-semibold text-slate-500 hover:text-slate-900 transition-colors py-5">Mercados</a>
            <a href="#" class="text-sm font-semibold text-slate-500 hover:text-slate-900 transition-colors py-5">Noticias</a>
          </nav>

          <div class="flex items-center gap-3">
             <button class="p-2 text-slate-400 hover:text-slate-600 transition-colors">
              <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
              </svg>
            </button>
            <div class="h-8 w-8 rounded-full bg-slate-200 border-2 border-white shadow-sm overflow-hidden">
               <img src="https://ui-avatars.com/api/?name=User&background=0D8ABC&color=fff" alt="Avatar" />
            </div>
          </div> -->
        </div>
      </div>
    </header>

    <!-- Área de Contenido -->
    <main class="flex-grow py-8 overflow-y-auto">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <!-- El contenido específico de la página se inyectará aquí -->
        <slot />
      </div>
    </main>

    <!-- Footer Simple -->
    <footer class="bg-white border-t border-slate-200 py-6">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        <p class="text-sm text-slate-400">
          &copy; 2026 MarketRadar.
        </p>
      </div>
    </footer>
  </div>
</template>

<style scoped>
/* Transición suave para el slot */
main {
  scrollbar-width: thin;
  scrollbar-color: #cbd5e1 transparent;
}
</style>
