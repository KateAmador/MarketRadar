// Formatea un número a USD
export const formatCurrency = (value: number): string => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(value);
};

// Formatea fecha ISO a formato legible (es-ES)
export const formatDate = (dateStr: string): string => {
  return new Date(dateStr).toLocaleDateString('es-ES', {
    day: '2-digit',
    month: 'short',
    year: 'numeric'
  });
};

// Calcula el porcentaje de retorno entre dos precios
export const calculateUpside = (from: number, to: number): number => {
  if (from <= 0) return 0;
  return ((to - from) / from) * 100;
};
