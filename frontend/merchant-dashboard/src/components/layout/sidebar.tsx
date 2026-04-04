'use client'
import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { cn } from '@/lib/utils'
import {
  LayoutDashboard, Package, ShoppingCart, Users, BarChart3,
  Settings, LogOut, Store, Tag, Truck, MessageSquare, Star,
  Bell, ChevronLeft, ChevronRight, Zap
} from 'lucide-react'
import { useAuthStore } from '@/store/auth'
import { useState } from 'react'

const navGroups = [
  {
    label: 'Overview',
    items: [
      { label: 'Dashboard', href: '/dashboard', icon: LayoutDashboard },
      { label: 'Analytics', href: '/dashboard/analytics', icon: BarChart3 },
    ]
  },
  {
    label: 'Catalogue',
    items: [
      { label: 'Products', href: '/dashboard/products', icon: Package },
      { label: 'Inventory', href: '/dashboard/inventory', icon: Store },
      { label: 'Pricing', href: '/dashboard/pricing', icon: Tag },
    ]
  },
  {
    label: 'Sales',
    items: [
      { label: 'Orders', href: '/dashboard/orders', icon: ShoppingCart },
      { label: 'Customers', href: '/dashboard/customers', icon: Users },
      { label: 'Shipping', href: '/dashboard/shipping', icon: Truck },
    ]
  },
  {
    label: 'Engage',
    items: [
      { label: 'Reviews', href: '/dashboard/reviews', icon: Star },
      { label: 'Support', href: '/dashboard/support', icon: MessageSquare },
      { label: 'Notifications', href: '/dashboard/notifications', icon: Bell },
    ]
  },
]

export function Sidebar() {
  const pathname = usePathname()
  const { logout, user } = useAuthStore()
  const [collapsed, setCollapsed] = useState(false)

  return (
    <aside className={cn(
      'flex flex-col h-screen transition-all duration-300 flex-shrink-0',
      collapsed ? 'w-16' : 'w-60'
    )} style={{background: 'var(--sidebar)', borderRight: '1px solid var(--sidebar-border)'}}>

      {/* Logo */}
      <div className="flex items-center justify-between px-4 py-5" style={{borderBottom: '1px solid var(--sidebar-border)'}}>
        {!collapsed && (
          <div className="flex items-center gap-2.5">
            <div className="h-7 w-7 rounded-lg flex items-center justify-center"
              style={{background: 'linear-gradient(135deg, #6366F1, #8B5CF6)'}}>
              <Zap className="h-4 w-4 text-white" />
            </div>
            <div>
              <p className="text-white text-sm font-semibold font-display">Aurixya</p>
              <p className="text-xs" style={{color: '#4B5563'}}>Merchant Hub</p>
            </div>
          </div>
        )}
        <button onClick={() => setCollapsed(!collapsed)}
          className="p-1.5 rounded-lg transition-colors"
          style={{color: '#4B5563'}}
          onMouseEnter={e => (e.currentTarget.style.color = '#9CA3AF')}
          onMouseLeave={e => (e.currentTarget.style.color = '#4B5563')}>
          {collapsed ? <ChevronRight className="h-4 w-4" /> : <ChevronLeft className="h-4 w-4" />}
        </button>
      </div>

      {/* Nav */}
      <nav className="flex-1 overflow-y-auto py-4 px-2 space-y-6">
        {navGroups.map(group => (
          <div key={group.label}>
            {!collapsed && (
              <p className="text-xs px-3 mb-2 font-medium uppercase tracking-widest"
                style={{color: '#374151'}}>
                {group.label}
              </p>
            )}
            <div className="space-y-0.5">
              {group.items.map(item => {
                const isActive = pathname === item.href || pathname.startsWith(item.href + '/')
                return (
                  <Link key={item.href} href={item.href}
                    title={collapsed ? item.label : undefined}
                    className={cn(
                      'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm transition-all duration-200',
                      collapsed && 'justify-center'
                    )}
                    style={isActive ? {
                      background: 'rgba(99,102,241,0.15)',
                      color: '#818CF8',
                    } : {
                      color: '#6B7280',
                    }}
                    onMouseEnter={e => { if (!isActive) { e.currentTarget.style.background = 'rgba(255,255,255,0.05)'; e.currentTarget.style.color = '#D1D5DB' }}}
                    onMouseLeave={e => { if (!isActive) { e.currentTarget.style.background = 'transparent'; e.currentTarget.style.color = '#6B7280' }}}>
                    <item.icon className="h-4 w-4 flex-shrink-0" />
                    {!collapsed && <span className="font-medium">{item.label}</span>}
                    {isActive && !collapsed && (
                      <div className="ml-auto h-1.5 w-1.5 rounded-full bg-indigo-400" />
                    )}
                  </Link>
                )
              })}
            </div>
          </div>
        ))}
      </nav>

      {/* Settings + User */}
      <div className="px-2 pb-4 space-y-0.5" style={{borderTop: '1px solid var(--sidebar-border)', paddingTop: '12px'}}>
        <Link href="/dashboard/settings"
          className="flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm transition-colors"
          style={{color: '#6B7280'}}
          onMouseEnter={e => { e.currentTarget.style.background = 'rgba(255,255,255,0.05)'; e.currentTarget.style.color = '#D1D5DB' }}
          onMouseLeave={e => { e.currentTarget.style.background = 'transparent'; e.currentTarget.style.color = '#6B7280' }}>
          <Settings className="h-4 w-4 flex-shrink-0" />
          {!collapsed && <span className="font-medium">Settings</span>}
        </Link>

        {!collapsed && user && (
          <div className="mx-2 mt-3 p-3 rounded-xl" style={{background: 'rgba(255,255,255,0.04)'}}>
            <div className="flex items-center gap-3">
              <div className="h-8 w-8 rounded-full flex items-center justify-center text-xs font-semibold text-white flex-shrink-0"
                style={{background: 'linear-gradient(135deg, #6366F1, #8B5CF6)'}}>
                {user.email?.[0]?.toUpperCase()}
              </div>
              <div className="min-w-0 flex-1">
                <p className="text-xs font-medium text-white truncate">{user.email}</p>
                <p className="text-xs capitalize" style={{color: '#4B5563'}}>{user.role}</p>
              </div>
              <button onClick={logout} title="Logout"
                className="p-1.5 rounded-lg transition-colors flex-shrink-0"
                style={{color: '#4B5563'}}
                onMouseEnter={e => { e.currentTarget.style.color = '#EF4444' }}
                onMouseLeave={e => { e.currentTarget.style.color = '#4B5563' }}>
                <LogOut className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        )}

        {collapsed && (
          <button onClick={logout}
            className="flex items-center justify-center w-full px-3 py-2.5 rounded-lg transition-colors"
            style={{color: '#6B7280'}}
            onMouseEnter={e => { e.currentTarget.style.color = '#EF4444' }}
            onMouseLeave={e => { e.currentTarget.style.color = '#6B7280' }}>
            <LogOut className="h-4 w-4" />
          </button>
        )}
      </div>
    </aside>
  )
}
