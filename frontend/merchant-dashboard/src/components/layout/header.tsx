'use client'
import { Bell, Search, Plus, ChevronDown } from 'lucide-react'
import { useAuthStore } from '@/store/auth'

interface HeaderProps {
  title: string
  subtitle?: string
  action?: { label: string; href: string }
}

export function Header({ title, subtitle, action }: HeaderProps) {
  const { user } = useAuthStore()

  return (
    <header className="h-16 flex items-center justify-between px-6 flex-shrink-0"
      style={{background: 'var(--surface)', borderBottom: '1px solid var(--border)'}}>
      <div>
        <h1 className="text-lg font-semibold font-display" style={{color: 'var(--text-1)'}}>{title}</h1>
        {subtitle && <p className="text-xs mt-0.5" style={{color: 'var(--text-3)'}}>{subtitle}</p>}
      </div>

      <div className="flex items-center gap-3">
        {/* Search */}
        <div className="relative hidden md:block">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-3.5 w-3.5"
            style={{color: 'var(--text-3)'}} />
          <input type="text" placeholder="Search anything..."
            className="pl-9 pr-4 py-2 text-sm rounded-xl border focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400 transition-all w-56"
            style={{background: 'var(--surface-2)', borderColor: 'var(--border)', color: 'var(--text-1)'}} />
        </div>

        {/* Notifications */}
        <button className="relative p-2 rounded-xl transition-colors"
          style={{background: 'var(--surface-2)', border: '1px solid var(--border)'}}>
          <Bell className="h-4 w-4" style={{color: 'var(--text-2)'}} />
          <span className="absolute top-1.5 right-1.5 h-1.5 w-1.5 rounded-full bg-red-500" />
        </button>

        {/* Action button */}
        {action && (
          <a href={action.href}
            className="hidden md:flex items-center gap-1.5 px-4 py-2 rounded-xl text-sm font-medium text-white transition-colors"
            style={{background: 'var(--accent)'}}>
            <Plus className="h-3.5 w-3.5" />
            {action.label}
          </a>
        )}

        {/* User */}
        <button className="flex items-center gap-2 pl-3 pr-2 py-1.5 rounded-xl border transition-colors"
          style={{background: 'var(--surface-2)', borderColor: 'var(--border)'}}>
          <div className="h-6 w-6 rounded-lg flex items-center justify-center text-xs font-semibold text-white"
            style={{background: 'linear-gradient(135deg, #6366F1, #8B5CF6)'}}>
            {user?.email?.[0]?.toUpperCase() || 'A'}
          </div>
          <span className="text-xs font-medium hidden md:block" style={{color: 'var(--text-2)'}}>
            {user?.email?.split('@')[0] || 'Admin'}
          </span>
          <ChevronDown className="h-3 w-3" style={{color: 'var(--text-3)'}} />
        </button>
      </div>
    </header>
  )
}
