import { cn } from '@/lib/utils'

const tones = {
  open: 'bg-open-wash text-open',
  muted: 'bg-muted text-muted-foreground',
  resolved: 'bg-ok-wash text-ok',
} as const

export function StatusPill({ status }: { status: 'open' | 'muted' | 'resolved' }) {
  return (
    <span className={cn('inline-flex rounded-full px-2 py-0.5 text-xs capitalize', tones[status])}>
      {status}
    </span>
  )
}
