import { cn } from '@/lib/utils'

export function BrandMark({ className }: { className?: string }) {
  return (
    <img
      src="/favicon.png"
      alt=""
      width={16}
      height={16}
      className={cn('size-4 shrink-0 rounded-[4px]', className)}
    />
  )
}
