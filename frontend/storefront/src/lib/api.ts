import axios from 'axios'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000'
const TENANT_ID = process.env.NEXT_PUBLIC_TENANT_ID || '479c9fb5-42cd-492e-b134-907544e26ee2'

export const api = axios.create({
  baseURL: API_URL,
  headers: { 'Content-Type': 'application/json', 'X-Tenant-ID': TENANT_ID },
})

api.interceptors.request.use((config) => {
  const token = typeof window !== 'undefined' ? localStorage.getItem('access_token') : null
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export const TENANT_ID_VALUE = TENANT_ID
export default api
