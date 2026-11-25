import type { InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        'flex h-9 w-full rounded-md border border-input bg-card px-3 text-sm outline-none ring-primary/30 placeholder:text-muted-foreground focus-visible:ring-2',
        className,
      )}
      {...props}
    />
  )
}
