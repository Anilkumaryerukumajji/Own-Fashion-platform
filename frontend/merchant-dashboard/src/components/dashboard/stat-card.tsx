import { Card, CardContent } from '@/components/ui/card'
import { cn } from '@/lib/utils'
import { LucideIcon } from 'lucide-react'

interface StatCardProps {
  title: string
  value: string | number
  change?: string
  changeType?: 'positive' | 'negative' | 'neutral'
  icon: LucideIcon
  iconColor?: string
}

export function StatCard({ title, value, change, changeType = 'neutral', icon: Icon, iconColor = 'bg-gray-100' }: StatCardProps) {
  return (
    <Card>
      <CardContent className="pt-6">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm font-medium text-gray-500">{title}</p>
            <p className="mt-1 text-2xl font-bold text-gray-900">{value}</p>
            {change && (
              <p className={cn('mt-1 text-xs font-medium',
                changeType === 'positive' ? 'text-green-600' :
                changeType === 'negative' ? 'text-red-600' : 'text-gray-500'
              )}>
                {change}
              </p>
            )}
          </div>
          <div className={cn('rounded-xl p-3', iconColor)}>
            <Icon className="h-6 w-6 text-gray-700" />
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
