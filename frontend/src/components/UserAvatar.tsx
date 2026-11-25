import { cn } from '@/lib/utils'

export function initials(name?: string, email?: string) {
  const n = name?.trim() ?? ''
  if (n) {
    const parts = n.split(/\s+/).filter(Boolean)
    if (parts.length >= 2) {
      return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
    }
    return n.slice(0, 2).toUpperCase()
  }
  const e = email?.trim() ?? ''
  return e.slice(0, 2).toUpperCase() || '?'
}

export function UserAvatar({
  name,
  email,
  hasAvatar,
  src,
  rev,
  tone = 'sidebar',
  className,
}: {
  name?: string
  email?: string
  hasAvatar?: boolean
  src?: string
  rev?: number | string
  tone?: 'sidebar' | 'page'
  className?: string
}) {
  const label = name?.trim() || email || 'User'
  if (hasAvatar) {
    const img = src ?? (rev ? `/api/me/avatar?v=${rev}` : '/api/me/avatar')
    return <img src={img} alt="" title={label} className={cn('size-7 shrink-0 rounded-full object-cover', className)} />
  }
  return (
    <span
      aria-hidden="true"
      title={label}
      className={cn(
        'flex size-7 shrink-0 items-center justify-center rounded-full text-[11px] font-medium',
        tone === 'page' ? 'bg-primary text-primary-foreground' : 'bg-sidebar-primary text-sidebar-primary-foreground',
        className,
      )}
    >
      {initials(name, email)}
    </span>
  )
}
