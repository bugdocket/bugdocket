import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ChevronsLeft, ChevronsRight } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { SelectBox } from '@/components/Field'
import { StatusPill } from '@/components/StatusPill'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type { EventListItem } from '@/lib/api'
import { formatCompactWhen, formatWhen } from '@/lib/time'
import { errorMessage } from '@/lib/errors'
import { cn } from '@/lib/utils'
import { ListErrorBanner } from '@/components/LoadError'

export const DEFAULT_PAGE_SIZE = 25
export const DEFAULT_SORT = 'timestamp'
export const DEFAULT_ORDER = 'desc'
const PAGE_SIZE_OPTIONS = [10, 25, 50]
const EMPTY: EventListItem[] = []
const DESC_FIRST = new Set(['timestamp'])

const headCell = 'h-auto overflow-hidden px-1.5 py-1.5 text-xs font-medium text-muted-foreground'
const bodyCell = 'overflow-hidden px-1.5 py-2.5'

function SortHead({
  field,
  label,
  sort,
  order,
  onSortChange,
  className,
  align = 'left',
}: {
  field: string
  label: string
  sort: string
  order: string
  onSortChange?: (sort: string, order: string) => void
  className?: string
  align?: 'left' | 'right'
}) {
  const active = sort === field
  const ariaSort = active ? (order === 'asc' ? 'ascending' : 'descending') : 'none'
  return (
    <TableHead className={cn(headCell, className)} aria-sort={ariaSort}>
      <button
        type="button"
        className={cn('inline-flex items-center gap-1', align === 'right' && 'w-full justify-end')}
        onClick={() => {
          const fallback = DESC_FIRST.has(field) ? 'desc' : 'asc'
          const nextOrder = !active ? fallback : order === 'asc' ? 'desc' : 'asc'
          onSortChange?.(field, nextOrder)
        }}
      >
        {label}
        {active ? (
          order === 'asc' ? (
            <ChevronUp className="size-3.5" />
          ) : (
            <ChevronDown className="size-3.5" />
          )
        ) : null}
      </button>
    </TableHead>
  )
}

function eventKey(id: string) {
  const compact = id.replace(/-/g, '')
  return compact.length > 8 ? compact.slice(0, 8) : compact
}

export function EventList({
  events,
  total = 0,
  page = 1,
  pageSize = DEFAULT_PAGE_SIZE,
  sort = DEFAULT_SORT,
  order = DEFAULT_ORDER,
  onPageChange,
  onPageSizeChange,
  onSortChange,
  loading,
  empty,
  error,
}: {
  events?: EventListItem[]
  total?: number
  page?: number
  pageSize?: number
  sort?: string
  order?: string
  onPageChange?: (page: number) => void
  onPageSizeChange?: (pageSize: number) => void
  onSortChange?: (sort: string, order: string) => void
  loading?: boolean
  empty: string
  error?: unknown
}) {
  const navigate = useNavigate()
  const rows = events ?? EMPTY
  const pageCount = Math.max(1, Math.ceil(total / pageSize))

  function open(row: EventListItem) {
    navigate({ to: '/events/$eventId', params: { eventId: row.event_id } })
  }

  function goTo(next: number) {
    if (next < 1 || next > pageCount || next === page) return
    onPageChange?.(next)
  }

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (error && !total) {
    return <p className="text-sm text-destructive">{errorMessage(error, 'Could not load this list. Try again.')}</p>
  }
  if (!total) return <p className="text-sm text-muted-foreground">{empty}</p>

  const from = (page - 1) * pageSize + 1
  const to = Math.min((page - 1) * pageSize + rows.length, total)
  const atStart = page <= 1
  const atEnd = page >= pageCount

  return (
    <div className="grid gap-3">
      {error ? <ListErrorBanner error={error} /> : null}
      <div className="min-w-0 overflow-hidden rounded-lg border border-border bg-card">
        <Table className="table-fixed">
          <TableHeader className="bg-background">
            <TableRow className="hover:bg-transparent">
              <TableHead className={cn(headCell, 'w-20 pl-3')}>Event</TableHead>
              <SortHead field="title" label="Issue" sort={sort} order={order} onSortChange={onSortChange} />
              <SortHead field="level" label="Level" sort={sort} order={order} onSortChange={onSortChange} className="w-[3.75rem]" />
              <SortHead
                field="timestamp"
                label="When"
                sort={sort}
                order={order}
                onSortChange={onSortChange}
                className="w-16"
                align="left"
              />
              <SortHead field="status" label="Status" sort={sort} order={order} onSortChange={onSortChange} className="w-20" />
              <TableHead className={cn(headCell, 'w-[5.5rem]')}>Project</TableHead>
              <TableHead className={cn(headCell, 'hidden w-20 md:table-cell')}>Team</TableHead>
              <SortHead
                field="environment"
                label="Environment"
                sort={sort}
                order={order}
                onSortChange={onSortChange}
                className="hidden w-[6.5rem] md:table-cell"
              />
              <TableHead className={cn(headCell, 'hidden w-16 pr-3 md:table-cell')}>Release</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((row) => (
              <TableRow
                key={row.event_id}
                tabIndex={0}
                onClick={() => open(row)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') open(row)
                }}
                className="cursor-pointer"
              >
                <TableCell className={cn(bodyCell, 'pl-3 font-mono text-xs')}>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span className="block truncate">{eventKey(row.event_id)}</span>
                    </TooltipTrigger>
                    <TooltipContent>{row.event_id}</TooltipContent>
                  </Tooltip>
                </TableCell>
                <TableCell className={cn(bodyCell, 'whitespace-normal')}>
                  <span className="block truncate font-mono text-xs text-primary">{row.issue_public_id}</span>
                  <span className="block truncate text-sm font-medium">{row.issue_title}</span>
                  {row.platform ? <span className="block truncate text-xs text-muted-foreground">{row.platform}</span> : null}
                </TableCell>
                <TableCell className={cn(bodyCell, 'text-xs capitalize')}>{row.level}</TableCell>
                <TableCell className={cn(bodyCell, 'text-xs text-muted-foreground')}>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span className="block truncate">{formatCompactWhen(row.timestamp)}</span>
                    </TooltipTrigger>
                    <TooltipContent>{formatWhen(row.timestamp)}</TooltipContent>
                  </Tooltip>
                </TableCell>
                <TableCell className={bodyCell}>
                  <StatusPill status={row.issue_status} />
                </TableCell>
                <TableCell className={cn(bodyCell, 'truncate font-mono text-xs')} title={row.project_key ?? 'Unassigned'}>
                  {row.project_key ?? 'Unassigned'}
                </TableCell>
                <TableCell className={cn(bodyCell, 'hidden truncate text-xs md:table-cell')}>
                  {row.team_name}
                </TableCell>
                <TableCell className={cn(bodyCell, 'hidden truncate text-xs md:table-cell')}>
                  {row.environment}
                </TableCell>
                <TableCell className={cn(bodyCell, 'hidden truncate pr-3 text-xs md:table-cell')}>
                  {row.release}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {from}–{to} of {total}
        </p>
        <div className="flex flex-wrap items-center gap-6">
          <div className="flex items-center gap-2">
            <span className="text-sm">Rows per page</span>
            <SelectBox
              aria-label="Rows per page"
              className="w-[4.5rem]"
              value={String(pageSize)}
              onValueChange={(v) => onPageSizeChange?.(Number(v))}
              options={PAGE_SIZE_OPTIONS.map((n) => ({ value: String(n), label: String(n) }))}
            />
          </div>
          <p className="text-sm font-medium">
            Page {page} of {pageCount}
          </p>
          <div className="flex items-center gap-1">
            <Button type="button" variant="outline" size="icon" aria-label="Go to first page" disabled={atStart} onClick={() => goTo(1)}>
              <ChevronsLeft />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label="Go to previous page"
              disabled={atStart}
              onClick={() => goTo(page - 1)}
            >
              <ChevronLeft />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label="Go to next page"
              disabled={atEnd}
              onClick={() => goTo(page + 1)}
            >
              <ChevronRight />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label="Go to last page"
              disabled={atEnd}
              onClick={() => goTo(pageCount)}
            >
              <ChevronsRight />
            </Button>
          </div>
        </div>
      </div>
    </div>
  )
}
