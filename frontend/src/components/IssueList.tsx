import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ChevronsLeft, ChevronsRight } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { SelectBox } from '@/components/Field'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { IssueActions } from '@/components/IssueActions'
import { IssueBulkActions, bulkError } from '@/components/IssueBulkActions'
import { IssueInspector } from '@/components/IssueInspector'
import { StatusPill } from '@/components/StatusPill'
import { UserAvatar } from '@/components/UserAvatar'
import { useIsMobile } from '@/hooks/use-mobile'
import { api, type Issue, type IssueBulkActionResult } from '@/lib/api'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { formatCompactWhen, formatWhen } from '@/lib/time'
import { errorMessage } from '@/lib/errors'
import { cn } from '@/lib/utils'
import { ListErrorBanner } from '@/components/LoadError'

export const DEFAULT_PAGE_SIZE = 25
export const DEFAULT_SORT = 'last_seen'
export const DEFAULT_ORDER = 'desc'
const PAGE_SIZE_OPTIONS = [10, 25, 50]
const EMPTY_ISSUES: Issue[] = []
const DESC_FIRST = new Set(['last_seen', 'count'])

export function projectKeyFromPath(pathname: string): string | undefined {
  const match = /^\/projects\/([^/]+)$/.exec(pathname)
  return match?.[1]
}

function stopRow(e: { stopPropagation: () => void }) {
  e.stopPropagation()
}

const headCell = 'h-auto px-1.5 py-1.5 text-xs font-medium text-muted-foreground'
const bodyCell = 'px-1.5 py-2.5'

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

export function IssueList({
  issues,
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
  hideProject,
}: {
  issues?: Issue[]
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
  hideProject?: boolean
}) {
  const navigate = useNavigate()
  const fromProject = useRouterState({ select: (s) => projectKeyFromPath(s.location.pathname) })
  const mobile = useIsMobile()
  const [previewId, setPreviewId] = useState<string | null>(null)
  const [selected, setSelected] = useState<Map<string, Issue>>(() => new Map())
  const [bulkMessage, setBulkMessage] = useState<string | null>(null)

  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const previewOn = !mobile && (boot.data?.user?.issue_preview ?? true)
  const rowActions = !previewOn
  const people = useQuery({ queryKey: ['users'], queryFn: api.users })
  const peopleById = useMemo(() => new Map((people.data ?? []).map((u) => [u.id, u])), [people.data])
  const rows = issues ?? EMPTY_ISSUES
  const pageIds = useMemo(() => rows.map((i) => i.public_id), [rows])
  const pageCount = Math.max(1, Math.ceil(total / pageSize))
  const preview = rows.find((i) => i.id === previewId) ?? null
  const selectedIssues = useMemo(() => {
    const fresh = new Map(rows.map((i) => [i.public_id, i]))
    return [...selected.values()].map((i) => fresh.get(i.public_id) ?? i)
  }, [selected, rows])
  const pageSelected = rows.filter((i) => selected.has(i.public_id)).length
  const allChecked = rows.length > 0 && pageSelected === rows.length
  const someChecked = pageSelected > 0 && !allChecked

  function open(issue: Issue) {
    navigate({
      to: '/issues/$id',
      params: { id: issue.public_id },
      state: fromProject ? { fromProject } : undefined,
    })
  }

  function onRow(issue: Issue) {
    if (!previewOn) {
      open(issue)
      return
    }
    setPreviewId((id) => (id === issue.id ? null : issue.id))
  }

  function goTo(next: number) {
    if (next < 1 || next > pageCount || next === page) return
    onPageChange?.(next)
  }

  function toggleOne(issue: Issue, on: boolean) {
    setSelected((prev) => {
      const next = new Map(prev)
      if (on) next.set(issue.public_id, issue)
      else next.delete(issue.public_id)
      return next
    })
  }

  function toggleAll(on: boolean) {
    setSelected((prev) => {
      const next = new Map(prev)
      if (on) {
        for (const issue of rows) next.set(issue.public_id, issue)
      } else {
        for (const id of pageIds) next.delete(id)
      }
      return next
    })
  }

  function onApplied(result: IssueBulkActionResult) {
    setBulkMessage(bulkError(result))
    if (result.errors.length) {
      const failed = new Set(result.errors.map((e) => e.id))
      setSelected((prev) => {
        const next = new Map<string, Issue>()
        for (const [id, issue] of prev) {
          if (failed.has(id)) next.set(id, issue)
        }
        return next
      })
      return
    }
    setSelected(new Map())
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
      {selectedIssues.length ? (
        <div className="grid gap-1">
          <IssueBulkActions
            issues={selectedIssues}
            onApplied={onApplied}
            onClear={() => {
              setSelected(new Map())
              setBulkMessage(null)
            }}
          />
          {bulkMessage ? <p className="text-sm text-destructive">{bulkMessage}</p> : null}
        </div>
      ) : null}
      <div className="flex min-w-0 items-start gap-3">
        <div className="min-w-0 flex-1 overflow-hidden rounded-lg border border-border bg-card">
          <Table className="table-fixed">
            <TableHeader className="bg-background">
              <TableRow className="hover:bg-transparent">
                <TableHead className={cn(headCell, 'w-10 pl-3')}>
                  <span className="flex justify-center" onClick={stopRow} onPointerDown={stopRow}>
                    <Checkbox
                      checked={allChecked ? true : someChecked ? 'indeterminate' : false}
                      onCheckedChange={(value) => toggleAll(value === true)}
                      aria-label="Select all on this page"
                    />
                  </span>
                </TableHead>
                <SortHead
                  field="id"
                  label="ID"
                  sort={sort}
                  order={order}
                  onSortChange={onSortChange}
                  className="w-[4.5rem]"
                />
                <SortHead field="title" label="Title" sort={sort} order={order} onSortChange={onSortChange} />
                <SortHead
                  field="status"
                  label="Status"
                  sort={sort}
                  order={order}
                  onSortChange={onSortChange}
                  className="w-20"
                />
                <SortHead
                  field="assignee"
                  label="Assignee"
                  sort={sort}
                  order={order}
                  onSortChange={onSortChange}
                  className="hidden w-20 md:table-cell"
                />
                <SortHead
                  field="count"
                  label="Count"
                  sort={sort}
                  order={order}
                  onSortChange={onSortChange}
                  className="hidden w-16 md:table-cell"
                  align="right"
                />
                <SortHead
                  field="last_seen"
                  label="Last seen"
                  sort={sort}
                  order={order}
                  onSortChange={onSortChange}
                  className={cn('hidden w-24 md:table-cell', !rowActions && 'pr-3')}
                  align="right"
                />
                {rowActions ? <TableHead className={cn(headCell, 'w-10 pr-3')} /> : null}
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((issue) => {
                const active = previewOn && preview?.id === issue.id
                const person = issue.assignee_id ? peopleById.get(issue.assignee_id) : undefined
                return (
                  <TableRow
                    key={issue.id}
                    tabIndex={0}
                    onClick={() => onRow(issue)}
                    onDoubleClick={() => open(issue)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') open(issue)
                    }}
                    className={cn(
                      'cursor-pointer hover:bg-transparent',
                      active && 'bg-navy-wash hover:bg-navy-wash',
                    )}
                  >
                    <TableCell className={cn(bodyCell, 'w-10 pl-3')}>
                      <span className="flex justify-center" onClick={stopRow} onPointerDown={stopRow}>
                        <Checkbox
                          checked={selected.has(issue.public_id)}
                          onCheckedChange={(value) => toggleOne(issue, value === true)}
                          aria-label={`Select ${issue.public_id}`}
                        />
                      </span>
                    </TableCell>
                    <TableCell className={cn(bodyCell, 'w-[4.5rem] font-mono text-xs text-primary')}>
                      {issue.public_id}
                    </TableCell>
                    <TableCell className={cn(bodyCell, 'min-w-0 overflow-hidden whitespace-normal')}>
                      <span className="block truncate text-sm font-medium">{issue.title}</span>
                      {hideProject ? null : (
                        <Badge className="mt-0.5 max-w-full">
                          <span className="truncate">{issue.project_name ?? 'Unassigned'}</span>
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell className={cn(bodyCell, 'w-20')}>
                      <StatusPill status={issue.status} />
                    </TableCell>
                    <TableCell className={cn(bodyCell, 'hidden w-20 md:table-cell')}>
                      {issue.assignee_id ? (
                        <UserAvatar
                          name={person?.name}
                          email={person?.email}
                          hasAvatar={person?.has_avatar}
                          src={`/api/users/${issue.assignee_id}/avatar`}
                          tone="page"
                          className="size-6 text-[10px]"
                        />
                      ) : (
                        <span className="size-6" />
                      )}
                    </TableCell>
                    <TableCell
                      className={cn(
                        bodyCell,
                        'hidden w-16 text-right text-xs tabular-nums md:table-cell',
                        issue.status === 'open' ? 'font-medium text-accent' : 'text-muted-foreground',
                      )}
                    >
                      {issue.count}×
                    </TableCell>
                    <TableCell
                      className={cn(
                        bodyCell,
                        'hidden w-24 text-right text-xs text-muted-foreground md:table-cell',
                        !rowActions && 'pr-3',
                      )}
                    >
                      <Tooltip>
                        <TooltipTrigger asChild>
                          <span>{formatCompactWhen(issue.last_seen)}</span>
                        </TooltipTrigger>
                        <TooltipContent>{formatWhen(issue.last_seen)}</TooltipContent>
                      </Tooltip>
                    </TableCell>
                    {rowActions ? (
                      <TableCell className={cn(bodyCell, 'w-10 pr-3')}>
                        <span className="flex justify-end" onClick={stopRow} onPointerDown={stopRow}>
                          <IssueActions issue={issue} menuIcon menuLabel={`Actions for ${issue.public_id}`} />
                        </span>
                      </TableCell>
                    ) : null}
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </div>
        {preview && previewOn ? <IssueInspector issue={preview} fromProject={fromProject} /> : null}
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
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label="Go to first page"
              disabled={atStart}
              onClick={() => goTo(1)}
            >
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
