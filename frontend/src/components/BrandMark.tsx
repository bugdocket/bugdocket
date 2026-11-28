import { cn } from '@/lib/utils'

export function BrandMark({
  className,
  tone = 'sidebar',
}: {
  className?: string
  tone?: 'sidebar' | 'page'
}) {
  return (
    <svg
      viewBox="0 0 24 24"
      width={20}
      height={20}
      aria-hidden
      className={cn('size-5 shrink-0 overflow-visible', className)}
    >
      <path
        d="M6.5 4h7L20 10.5V17.5A4 4 0 0 1 16 21.5H6.5A4 4 0 0 1 2.5 17.5V8A4 4 0 0 1 6.5 4Z"
        fill="none"
        stroke="currentColor"
        strokeWidth={2.25}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
      <path
        d="M13.5 4 20 10.5H13.5Z"
        className={tone === 'page' ? 'fill-none stroke-current' : 'fill-accent'}
        strokeWidth={tone === 'page' ? 2.25 : undefined}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
    </svg>
  )
}
