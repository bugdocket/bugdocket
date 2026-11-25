import { cn } from '@/lib/utils'

export function BrandMark({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn('relative size-4 shrink-0 rounded-[4px] bg-primary', className)}
    >
      <span className="absolute top-0 right-0 border-t-0 border-r-[7px] border-b-[7px] border-l-0 border-r-accent border-b-transparent" />
    </span>
  )
}
