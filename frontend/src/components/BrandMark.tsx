import { cn } from '@/lib/utils'

export function BrandMark({
  className,
  tone = 'sidebar',
}: {
  className?: string
  tone?: 'sidebar' | 'page'
}) {
  const page = tone === 'page'
  return (
    <svg
      viewBox="83 71 196 196"
      width={22}
      height={22}
      aria-hidden
      className={cn('size-[22px] shrink-0', className)}
    >
      <path
        d="M118 78h92l62 62v92a28 28 0 0 1-28 28H118a28 28 0 0 1-28-28V106a28 28 0 0 1 28-28z"
        fill="none"
        stroke="currentColor"
        strokeWidth={14}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
      <path
        d="M210 78l62 62H210z"
        className={page ? 'fill-none stroke-current' : 'fill-accent'}
        strokeWidth={page ? 14 : undefined}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
    </svg>
  )
}
