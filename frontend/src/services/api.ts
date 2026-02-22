import axios, { type AxiosInstance, type AxiosError } from 'axios';

// Cliente HTTP configurado para el backend
const apiClient: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  headers: {
    'Content-Type': 'application/json',
    'Accept': 'application/json',
  },
  timeout: 10000,
});

// Interceptor para normalizar errores de API
apiClient.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const message = (error.response?.data as any)?.error || error.message || 'Error desconocido de red';
    console.error(`[API Error] ${error.config?.url}:`, message);
    
    return Promise.reject({
      ...error,
      message,
    });
  }
);

export default apiClient;
