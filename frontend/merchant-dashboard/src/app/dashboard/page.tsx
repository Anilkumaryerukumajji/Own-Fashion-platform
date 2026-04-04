'use client'
import { useEffect, useState } from 'react'
import { DashboardLayout } from '@/components/layout/dashboard-layout'
import { StatCard } from '@/components/dashboard/stat-card'
import { ShoppingCart, Users, Package, TrendingUp, Store, Star, ArrowRight, Clock } from 'lucide-react'
import { formatCurrency, formatDate, getStatusColor } from '@/lib/utils'
import api from '@/lib/api'
import Link from 'next/link'

const quickActions = [
  { label: 'Add Product', href: '/dashboard/products/new', icon: Package, color: '#6366F1', bg: '#EEF2FF' },
  { label: 'View Orders', href: '/dashboard/orders', icon: ShoppingCart, color: '#10B981', bg: '#ECFDF5' },
  { label: 'Customers', href: '/dashboard/customers', icon: Users, color: '#F59E0B', bg: '#FFFBEB' },
  { label: 'Analytics', href: '/dashboard/analytics', icon: TrendingUp, color: '#3B82F6', bg: '#EFF6FF' },
]

export default function DashboardPage() {
  const [stats, setStats] = useState({ total_orders: 0, total_users: 0, total_products: 0, total_revenue: 0, active_tenants: 0 })
  const [recentOrders, setRecentOrders] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    async function fetchData() {
      try {
        const [statsRes, ordersRes] = await Promise.allSettled([
          api.get('/api/v1/admin/stats'),
          api.get('/api/v1/orders?limit=5'),
        ])
        if (statsRes.status === 'fulfilled') setStats(statsRes.value.data.data || stats)
        if (ordersRes.status === 'fulfilled') setRecentOrders(ordersRes.value.data.data?.orders || [])
      } catch (e) {}
      finally { setLoading(false) }
    }
    fetchData()
  }, [])

  return (
    <DashboardLayout
      title="Dashboard"
      subtitle="Welcome back, here's what's happening"
      action={{ label: 'Add Product', href: '/dashboard/products/new' }}
    >
      {/* Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <StatCard title="Total Revenue" value={formatCurrency(stats.total_revenue)}
          icon={TrendingUp} iconBg="#ECFDF5" iconColor="#10B981"
          change="+12.5% from last month" changeType="positive" />
        <StatCard title="Total Orders" value={stats.total_orders}
          icon={ShoppingCart} iconBg="#EEF2FF" iconColor="#6366F1"
          change="+8.2% from last month" changeType="positive" />
        <StatCard title="Customers" value={stats.total_users}
          icon={Users} iconBg="#FFF7ED" iconColor="#F97316"
          change="+5.1% from last month" changeType="positive" />
        <StatCard title="Products" value={stats.total_products}
          icon={Package} iconBg="#F0FDF4" iconColor="#22C55E"
          change={`${stats.active_tenants} active stores`} changeType="neutral" />
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
        {/* Recent Orders */}
        <div className="xl:col-span-2 rounded-2xl overflow-hidden"
          style={{background: 'var(--surface)', border: '1px solid var(--border)'}}>
          <div className="flex items-center justify-between px-6 py-4"
            style={{borderBottom: '1px solid var(--border)'}}>
            <div>
              <h3 className="text-sm font-semibold font-display" style={{color: 'var(--text-1)'}}>Recent Orders</h3>
              <p className="text-xs mt-0.5" style={{color: 'var(--text-3)'}}>Latest transactions</p>
            </div>
            <Link href="/dashboard/orders"
              className="flex items-center gap-1 text-xs font-medium transition-colors"
              style={{color: 'var(--accent)'}}>
              View all <ArrowRight className="h-3 w-3" />
            </Link>
          </div>

          {loading ? (
            <div className="p-6 space-y-4">
              {[...Array(4)].map((_, i) => (
                <div key={i} className="flex items-center gap-4 animate-pulse">
                  <div className="h-9 w-9 rounded-xl flex-shrink-0" style={{background: 'var(--surface-3)'}} />
                  <div className="flex-1 space-y-2">
                    <div className="h-3 rounded w-1/3" style={{background: 'var(--surface-3)'}} />
                    <div className="h-3 rounded w-1/4" style={{background: 'var(--surface-3)'}} />
                  </div>
                  <div className="h-3 rounded w-16" style={{background: 'var(--surface-3)'}} />
                </div>
              ))}
            </div>
          ) : recentOrders.length === 0 ? (
            <div className="py-16 text-center">
              <ShoppingCart className="h-10 w-10 mx-auto mb-3" style={{color: 'var(--text-3)'}} />
              <p className="text-sm font-medium" style={{color: 'var(--text-2)'}}>No orders yet</p>
              <p className="text-xs mt-1" style={{color: 'var(--text-3)'}}>Orders will appear here once customers start buying</p>
            </div>
          ) : (
            <div className="divide-y" style={{borderColor: 'var(--border)'}}>
              {recentOrders.map((order) => (
                <div key={order.id} className="flex items-center gap-4 px-6 py-4 hover:bg-gray-50 transition-colors">
                  <div className="h-9 w-9 rounded-xl flex items-center justify-center flex-shrink-0"
                    style={{background: 'var(--surface-3)'}}>
                    <ShoppingCart className="h-4 w-4" style={{color: 'var(--text-3)'}} />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-semibold" style={{color: 'var(--text-1)'}}>#{order.order_number}</p>
                    <p className="text-xs mt-0.5 flex items-center gap-1" style={{color: 'var(--text-3)'}}>
                      <Clock className="h-3 w-3" /> {formatDate(order.created_at)}
                    </p>
                  </div>
                  <span className={`text-xs font-medium px-2.5 py-1 rounded-full ${getStatusColor(order.status)}`}>
                    {order.status}
                  </span>
                  <p className="text-sm font-bold flex-shrink-0" style={{color: 'var(--text-1)'}}>
                    {formatCurrency(order.total_amount)}
                  </p>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Right column */}
        <div className="space-y-6">
          {/* Quick Actions */}
          <div className="rounded-2xl p-5" style={{background: 'var(--surface)', border: '1px solid var(--border)'}}>
            <h3 className="text-sm font-semibold font-display mb-4" style={{color: 'var(--text-1)'}}>Quick Actions</h3>
            <div className="grid grid-cols-2 gap-3">
              {quickActions.map(action => (
                <Link key={action.href} href={action.href}
                  className="flex flex-col items-center gap-2 p-4 rounded-xl transition-all hover:scale-105 hover:shadow-sm text-center"
                  style={{background: action.bg}}>
                  <action.icon className="h-5 w-5" style={{color: action.color}} />
                  <span className="text-xs font-medium" style={{color: action.color}}>{action.label}</span>
                </Link>
              ))}
            </div>
          </div>

          {/* Store Health */}
          <div className="rounded-2xl p-5" style={{background: 'var(--surface)', border: '1px solid var(--border)'}}>
            <h3 className="text-sm font-semibold font-display mb-4" style={{color: 'var(--text-1)'}}>Store Health</h3>
            <div className="space-y-3">
              {[
                { label: 'Products Listed', value: stats.total_products, max: 100, color: '#6366F1' },
                { label: 'Orders Fulfilled', value: 0, max: stats.total_orders || 1, color: '#10B981' },
                { label: 'Customer Rating', value: 4.8, max: 5, color: '#F59E0B' },
              ].map(item => (
                <div key={item.label}>
                  <div className="flex justify-between text-xs mb-1.5">
                    <span style={{color: 'var(--text-2)'}}>{item.label}</span>
                    <span className="font-medium" style={{color: 'var(--text-1)'}}>{item.value}</span>
                  </div>
                  <div className="h-1.5 rounded-full" style={{background: 'var(--surface-3)'}}>
                    <div className="h-1.5 rounded-full transition-all"
                      style={{width: `${Math.min((Number(item.value) / item.max) * 100, 100)}%`, background: item.color}} />
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </DashboardLayout>
  )
}
