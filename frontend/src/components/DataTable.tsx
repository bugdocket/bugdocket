import { useState } from 'react'
import type { ReactNode } from 'react'
import { ListErrorBanner } from '@/components/LoadError'
import { Button } from '@/components/ui/button'
import { errorMessage } from '@/lib/errors'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

const PAGE_SIZE = 25

export type Column<T> = {
  header: string
  className?: string
  cell: (row: T) => ReactNode
}

export function DataTable<T>({
  columns,
  rows,
  loading,
  empty,
  error,
  rowKey,
  onRowClick,
}: {
  columns: Column<T>[]
  rows?: T[]
  loading?: boolean
  empty: string
  error?: unknown
  rowKey: (row: T) => string
  onRowClick?: (row: T) => void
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
      <div className="rounded-lg border border-border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map((c) => (
                <TableHead key={c.header} className={c.className}>
                  {c.header}
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {slice.map((row) => (
              <TableRow
                key={rowKey(row)}
                className={onRowClick ? 'cursor-pointer' : undefined}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
              >
                {columns.map((c) => (
                  <TableCell key={c.header} className={c.className}>
                    {c.cell(row)}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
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
