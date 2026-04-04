export interface User {
  id: string
  email: string
  role: string
  tenant_id: string
}

export interface Tenant {
  id: string
  brand_name: string
  domain: string
  plan_type: string
  status: string
}

export interface Product {
  id: string
  name: string
  slug: string
  brand: string
  status: string
  category_id: string
  description: string
  tags: string[]
  images: string[]
  variants: Variant[]
  created_at: string
}

export interface Variant {
  id: string
  product_id: string
  sku: string
  size: string
  color: string
  price: number
  compare_price: number
  is_active: boolean
}

export interface Order {
  id: string
  order_number: string
  status: string
  total_amount: number
  currency: string
  user_id: string
  created_at: string
  items: OrderItem[]
}

export interface OrderItem {
  id: string
  product_id: string
  variant_id: string
  name: string
  sku: string
  quantity: number
  unit_price: number
  total_price: number
}

export interface DashboardStats {
  total_tenants: number
  total_users: number
  total_products: number
  total_orders: number
  total_revenue: number
  active_tenants: number
}

export interface AuthResponse {
  tokens: {
    access_token: string
    refresh_token: string
    expires_at: string
  }
  user: {
    id: string
    email: string
    role: string
    tenant_id: string
  }
}
