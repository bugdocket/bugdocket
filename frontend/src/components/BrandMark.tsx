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
    <span className={cn('inline-grid size-[22px] shrink-0', className)} aria-hidden>
      <img
        src="/logo-light.svg"
        alt=""
        className={cn('col-start-1 row-start-1 size-full', page ? 'dark:hidden' : 'hidden')}
      />
      <img
        src="/logo-dark.svg"
        alt=""
        className={cn('col-start-1 row-start-1 size-full', page ? 'hidden dark:block' : 'block')}
      />
    </span>
  )
}
