import { Fragment, useState, type ReactNode } from 'react'
import { ListErrorBanner } from '@/components/LoadError'
import { Button } from '@/components/ui/button'
import { errorMessage } from '@/lib/errors'

const PAGE_SIZE = 25

export function CardList<T>({
  rows,
  loading,
  empty,
  error,
  rowKey,
  render,
}: {
  rows?: T[]
  loading?: boolean
  empty: string
  error?: unknown
  rowKey: (row: T) => string
  render: (row: T) => ReactNode
}) {
  const [page, setPage] = useState(0)
  const all = rows ?? []
  const total = all.length
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const safePage = Math.min(page, pageCount - 1)
  const slice = all.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE)

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (error && !total) {
    return <p className="text-sm text-destructive">{errorMessage(error, 'Could not load this list. Try again.')}</p>
  }
  if (!total) return <p className="text-sm text-muted-foreground">{empty}</p>

  const from = safePage * PAGE_SIZE + 1
  const to = Math.min((safePage + 1) * PAGE_SIZE, total)

  return (
    <div className="grid gap-3">
      {error ? <ListErrorBanner error={error} /> : null}
      <div className="min-w-0 overflow-hidden rounded-lg border border-border bg-card">
        {slice.map((row) => (
          <Fragment key={rowKey(row)}>{render(row)}</Fragment>
        ))}
      </div>
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {from}–{to} of {total}
        </p>
        {pageCount > 1 ? (
          <div className="flex gap-1">
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={safePage === 0}
              onClick={() => setPage(safePage - 1)}
            >
              Previous
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={safePage >= pageCount - 1}
              onClick={() => setPage(safePage + 1)}
            >
              Next
            </Button>
          </div>
        ) : null}
      </div>
    </div>
  )
}

export function ListRow({
  label,
  onOpen,
  actions,
  children,
}: {
  label: string
  onOpen?: () => void
  actions?: ReactNode
  children: ReactNode
}) {
  const body = onOpen ? (
    <button
      type="button"
      aria-label={label}
      onClick={onOpen}
      className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-left focus-visible:bg-navy-wash focus-visible:outline-none"
    >
      {children}
    </button>
  ) : (
    <div className="flex min-w-0 flex-1 items-center gap-3">{children}</div>
  )

  return (
    <div className="flex items-center gap-3 border-b border-border px-3 py-2 last:border-b-0 hover:bg-muted/50">
      {body}
      {actions ? <div className="flex shrink-0 items-center gap-0.5">{actions}</div> : null}
    </div>
  )
}
