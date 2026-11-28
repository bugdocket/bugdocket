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
      className={cn('size-5 shrink-0', className)}
    >
      <path
        d="M6 3h7L21 11v7a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3V6a3 3 0 0 1 3-3z"
        fill="none"
        stroke="currentColor"
        strokeWidth={2.25}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
      <path d="M13 3h8v8z" className={tone === 'page' ? 'fill-current' : 'fill-accent'} />
    </svg>
  )
}
