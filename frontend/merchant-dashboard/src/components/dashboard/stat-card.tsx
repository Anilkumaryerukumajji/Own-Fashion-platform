import { LucideIcon, TrendingUp, TrendingDown } from 'lucide-react'
import { cn } from '@/lib/utils'

interface StatCardProps {
  title: string
  value: string | number
  change?: string
  changeType?: 'positive' | 'negative' | 'neutral'
  icon: LucideIcon
  iconBg?: string
  iconColor?: string
}

export function StatCard({ title, value, change, changeType = 'neutral', icon: Icon, iconBg = '#EEF2FF', iconColor = '#6366F1' }: StatCardProps) {
  return (
    <div className="rounded-2xl p-5 transition-shadow hover:shadow-md"
      style={{background: 'var(--surface)', border: '1px solid var(--border)'}}>
      <div className="flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <p className="text-xs font-medium uppercase tracking-wider truncate" style={{color: 'var(--text-3)'}}>
            {title}
          </p>
          <p className="text-2xl font-bold mt-2 font-display" style={{color: 'var(--text-1)'}}>
            {value}
          </p>
          {change && (
            <div className={cn(
              'flex items-center gap-1 mt-2 text-xs font-medium',
              changeType === 'positive' ? 'text-emerald-600' :
              changeType === 'negative' ? 'text-red-500' : 'text-gray-500'
            )}>
              {changeType === 'positive' && <TrendingUp className="h-3 w-3" />}
              {changeType === 'negative' && <TrendingDown className="h-3 w-3" />}
              {change}
            </div>
          )}
        </div>
        <div className="h-11 w-11 rounded-xl flex items-center justify-center flex-shrink-0 ml-3"
          style={{background: iconBg}}>
          <Icon className="h-5 w-5" style={{color: iconColor}} />
        </div>
      </div>
    </div>
  )
}
