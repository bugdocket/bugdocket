import { ChevronDown, EllipsisVertical, RefreshCw } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

export function ActionsMenu({
  children,
  label,
  icon,
}: {
  children: ReactNode
  label?: string
  icon?: boolean
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        {icon ? (
          <Button type="button" variant="ghost" size="icon-sm" aria-label={label ?? 'More actions'}>
            <EllipsisVertical className="size-4" />
          </Button>
        ) : (
          <Button type="button" variant="outline" size="sm" aria-label={label}>
            Actions
            <ChevronDown className="size-3.5" />
          </Button>
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-56 whitespace-nowrap">
        {children}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

export function PageToolbar({
  title,
  description,
  filters,
  onRefresh,
  refreshing,
  actions,
}: {
  title: ReactNode
  description?: ReactNode
  filters?: ReactNode
  onRefresh?: () => void
  refreshing?: boolean
  actions?: ReactNode
}) {
  return (
    <div className="mb-4 grid gap-3">
      <div className="flex flex-wrap items-start justify-between gap-3">
        {typeof title === 'string' ? (
          <h1 className="min-w-0 text-xl font-semibold tracking-tight">{title}</h1>
        ) : (
          title
        )}
        {onRefresh || actions ? (
          <div className="flex shrink-0 items-center gap-2">
            {onRefresh ? (
              <Button type="button" variant="outline" size="sm" onClick={onRefresh} disabled={refreshing}>
                <RefreshCw className={cn('size-3.5', refreshing && 'animate-spin')} />
                Refresh
              </Button>
            ) : null}
            {actions ? <ActionsMenu>{actions}</ActionsMenu> : null}
          </div>
        ) : null}
      </div>
      {description ? <div className="text-sm text-muted-foreground">{description}</div> : null}
      {filters}
    </div>
  )
}
