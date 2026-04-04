'use client'
import { useEffect, useState } from 'react'
import { DashboardLayout } from '@/components/layout/dashboard-layout'
import { StatCard } from '@/components/dashboard/stat-card'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { ShoppingCart, Users, Package, TrendingUp, Store, Star } from 'lucide-react'
import { formatCurrency, formatDate, getStatusColor } from '@/lib/utils'
import api from '@/lib/api'

export default function DashboardPage() {
  const [stats, setStats] = useState({
    total_orders: 0,
    total_users: 0,
    total_products: 0,
    total_revenue: 0,
    active_tenants: 0,
    avg_rating: 0,
  })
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
    <DashboardLayout title="Dashboard">
      {/* Stats Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-4 mb-6">
        <div className="xl:col-span-2">
          <StatCard title="Total Orders" value={stats.total_orders} icon={ShoppingCart} iconColor="bg-blue-50" change="+12% this month" changeType="positive" />
        </div>
        <div className="xl:col-span-2">
          <StatCard title="Total Revenue" value={formatCurrency(stats.total_revenue)} icon={TrendingUp} iconColor="bg-green-50" change="+8% this month" changeType="positive" />
        </div>
        <div className="xl:col-span-2">
          <StatCard title="Total Customers" value={stats.total_users} icon={Users} iconColor="bg-purple-50" change="+5% this month" changeType="positive" />
        </div>
        <div className="xl:col-span-2">
          <StatCard title="Total Products" value={stats.total_products} icon={Package} iconColor="bg-orange-50" />
        </div>
        <div className="xl:col-span-2">
          <StatCard title="Active Stores" value={stats.active_tenants} icon={Store} iconColor="bg-pink-50" />
        </div>
        <div className="xl:col-span-2">
          <StatCard title="Avg Rating" value={`${stats.avg_rating || '4.8'} ★`} icon={Star} iconColor="bg-yellow-50" />
        </div>
      </div>

      {/* Recent Orders */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2">
          <Card>
            <CardHeader>
              <CardTitle>Recent Orders</CardTitle>
            </CardHeader>
            <CardContent className="p-0">
              {loading ? (
                <div className="p-6 text-center text-sm text-gray-500">Loading...</div>
              ) : recentOrders.length === 0 ? (
                <div className="p-6 text-center text-sm text-gray-500">No orders yet</div>
              ) : (
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b border-gray-200 text-xs text-gray-500 uppercase">
                      <th className="px-6 py-3 text-left">Order</th>
                      <th className="px-6 py-3 text-left">Status</th>
                      <th className="px-6 py-3 text-left">Amount</th>
                      <th className="px-6 py-3 text-left">Date</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-100">
                    {recentOrders.map((order) => (
                      <tr key={order.id} className="hover:bg-gray-50">
                        <td className="px-6 py-4 font-medium">#{order.order_number}</td>
                        <td className="px-6 py-4">
                          <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${getStatusColor(order.status)}`}>
                            {order.status}
                          </span>
                        </td>
                        <td className="px-6 py-4">{formatCurrency(order.total_amount)}</td>
                        <td className="px-6 py-4 text-gray-500">{formatDate(order.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Quick Actions */}
        <div>
          <Card>
            <CardHeader>
              <CardTitle>Quick Actions</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              {[
                { label: 'Add New Product', href: '/dashboard/products/new', color: 'bg-black text-white' },
                { label: 'View All Orders', href: '/dashboard/orders', color: 'bg-gray-100 text-gray-900' },
                { label: 'Manage Inventory', href: '/dashboard/inventory', color: 'bg-gray-100 text-gray-900' },
                { label: 'View Analytics', href: '/dashboard/analytics', color: 'bg-gray-100 text-gray-900' },
                { label: 'Customer Support', href: '/dashboard/support', color: 'bg-gray-100 text-gray-900' },
              ].map((action) => (<a
                
                  key={action.href}
                  href={action.href}
                  className={`block w-full text-center py-2.5 px-4 rounded-lg text-sm font-medium transition-opacity hover:opacity-80 ${action.color}`}
                >
                  {action.label}
                </a>
              ))}
            </CardContent>
          </Card>
        </div>
      </div>
    </DashboardLayout>
  )
}
