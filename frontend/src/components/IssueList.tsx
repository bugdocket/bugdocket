import { useEffect, useState } from 'react'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { IssueInspector } from '@/components/IssueInspector'
import { StatusPill } from '@/components/StatusPill'
import { UserAvatar } from '@/components/UserAvatar'
import { useIsMobile } from '@/hooks/use-mobile'
import type { Issue } from '@/lib/api'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { formatCompactWhen, formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'

const PAGE_SIZE = 25

export function projectKeyFromPath(pathname: string): string | undefined {
  const match = /^\/projects\/([^/]+)$/.exec(pathname)
  return match?.[1]
}

export function IssueList({
  issues,
  loading,
  empty,
  hideProject,
}: {
  issues?: Issue[]
  loading?: boolean
  empty: string
  hideProject?: boolean
}) {
  const navigate = useNavigate()
  const fromProject = useRouterState({ select: (s) => projectKeyFromPath(s.location.pathname) })
  const mobile = useIsMobile()
  const [page, setPage] = useState(0)
  const [selectedId, setSelectedId] = useState<string | null>(null)

  const all = issues ?? []
  const total = all.length
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const safePage = Math.min(page, pageCount - 1)
  const slice = all.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE)
  const selected = slice.find((i) => i.id === selectedId) ?? slice[0] ?? null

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

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>
  if (!total) return <p className="text-sm text-muted-foreground">{empty}</p>

  const from = safePage * PAGE_SIZE + 1
  const to = Math.min((safePage + 1) * PAGE_SIZE, total)

  return (
    <div className="grid gap-3">
      <div className="flex min-w-0 items-start gap-3">
        <div className="min-w-0 flex-1 overflow-hidden rounded-lg border border-border bg-card">
          {slice.map((issue) => {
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
