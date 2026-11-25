import { useEffect, useState } from 'react'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { SelectBox } from '@/components/Field'
import { IssueInspector } from '@/components/IssueInspector'
import { StatusPill } from '@/components/StatusPill'
import { UserAvatar } from '@/components/UserAvatar'
import { useIsMobile } from '@/hooks/use-mobile'
import type { Issue } from '@/lib/api'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { formatCompactWhen, formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'

export const DEFAULT_PAGE_SIZE = 25
const PAGE_SIZE_OPTIONS = [10, 25, 50]

export function projectKeyFromPath(pathname: string): string | undefined {
  const match = /^\/projects\/([^/]+)$/.exec(pathname)
  return match?.[1]
}

export function IssueList({
  issues,
  total = 0,
  page = 1,
  pageSize = DEFAULT_PAGE_SIZE,
  onPageChange,
  onPageSizeChange,
  loading,
  empty,
  hideProject,
}: {
  issues?: Issue[]
  total?: number
  page?: number
  pageSize?: number
  onPageChange?: (page: number) => void
  onPageSizeChange?: (pageSize: number) => void
  loading?: boolean
  empty: string
  hideProject?: boolean
}) {
  const navigate = useNavigate()
  const fromProject = useRouterState({ select: (s) => projectKeyFromPath(s.location.pathname) })
  const mobile = useIsMobile()
  const [selectedId, setSelectedId] = useState<string | null>(null)

  const rows = issues ?? []
  const pageCount = Math.max(1, Math.ceil(total / pageSize))
  const selected = rows.find((i) => i.id === selectedId) ?? rows[0] ?? null

  useEffect(() => {
    if (!selected) {
      setSelectedId(null)
      return
    }
    if (selectedId !== selected.id) setSelectedId(selected.id)
  }, [selected, selectedId])

  function open(issue: Issue) {
    navigate({
      to: '/issues/$id',
      params: { id: issue.public_id },
      state: fromProject ? { fromProject } : undefined,
    })
  }

  function onRow(issue: Issue) {
    if (mobile) {
      open(issue)
      return
    }
    setSelectedId(issue.id)
  }

  function goTo(next: number) {
    if (next < 1 || next > pageCount || next === page) return
    onPageChange?.(next)
  }

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!total) return <p className="text-sm text-muted-foreground">{empty}</p>

  const from = (page - 1) * pageSize + 1
  const to = Math.min((page - 1) * pageSize + rows.length, total)
  const atStart = page <= 1
  const atEnd = page >= pageCount

  return (
    <div className="grid gap-3">
      <div className="flex min-w-0 items-start gap-3">
        <div className="min-w-0 flex-1 overflow-hidden rounded-lg border border-border bg-card">
          {rows.map((issue) => {
            const active = !mobile && selected?.id === issue.id
            return (
              <div
                key={issue.id}
                role="button"
                tabIndex={0}
                onClick={() => onRow(issue)}
                onDoubleClick={() => open(issue)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') open(issue)
                }}
                className={cn(
                  'grid cursor-pointer grid-cols-[4.5rem_minmax(0,1fr)_auto] items-center gap-3 border-b border-border px-3 py-2.5 last:border-b-0 md:grid-cols-[4.5rem_minmax(0,1fr)_auto_1.75rem_2.75rem_3.25rem]',
                  active && 'bg-navy-wash',
                )}
              >
                <span className="font-mono text-xs text-primary">{issue.public_id}</span>
                <span className="min-w-0">
                  <span className="block truncate text-sm font-medium">{issue.title}</span>
                  {hideProject ? null : (
                    <Badge className="mt-0.5 max-w-full">
                      <span className="truncate">{issue.project_name ?? 'Unassigned'}</span>
                    </Badge>
                  )}
                </span>
                <StatusPill status={issue.status} />
                <span className="hidden md:flex md:justify-end">
                  {issue.assignee_id ? (
                    <UserAvatar
                      name={issue.assignee_name ?? undefined}
                      email={issue.assignee_email ?? undefined}
                      hasAvatar={issue.assignee_has_avatar}
                      src={`/api/users/${issue.assignee_id}/avatar`}
                      tone="page"
                      className="size-6 text-[10px]"
                    />
                  ) : (
                    <span className="size-6" />
                  )}
                </span>
                <span
                  className={cn(
                    'hidden text-right text-xs tabular-nums md:block',
                    issue.status === 'open' ? 'font-medium text-accent' : 'text-muted-foreground',
                  )}
                >
                  {issue.count}×
                </span>
                <span className="hidden text-right text-xs text-muted-foreground md:block">
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span>{formatCompactWhen(issue.last_seen)}</span>
                    </TooltipTrigger>
                    <TooltipContent>{formatWhen(issue.last_seen)}</TooltipContent>
                  </Tooltip>
                </span>
              </div>
            )
          })}
        </div>
        {selected && !mobile ? <IssueInspector issue={selected} fromProject={fromProject} /> : null}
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
