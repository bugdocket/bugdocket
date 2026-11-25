import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function Badge({
  className,
  children,
  kind,
}: {
  className?: string
  children: ReactNode
  kind?: string
}) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-md border border-border bg-muted px-1.5 py-0.5 text-xs font-medium text-muted-foreground',
        kind && 'gap-1',
        className,
      )}
    >
      {kind ? <span className="font-bold">{kind}:</span> : null}
      {children}
    </span>
  )
}
