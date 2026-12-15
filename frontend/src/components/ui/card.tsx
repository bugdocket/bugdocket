import type { HTMLAttributes } from 'react'
import { CornerMark } from '@/components/CornerMark'
import { cn } from '@/lib/utils'

export function Card({
  className,
  corner = true,
  children,
  ...props
}: HTMLAttributes<HTMLDivElement> & { corner?: boolean }) {
  return (
    <div
      className={cn('relative rounded-lg border border-border bg-card p-6 shadow-sm', className)}
      {...props}
    >
      {corner ? <CornerMark /> : null}
      {children}
    </div>
  )
}
