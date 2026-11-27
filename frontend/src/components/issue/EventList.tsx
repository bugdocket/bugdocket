import { useState } from 'react'
import type { IssueEventSummary } from '@/lib/api'
import { formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const PAGE_SIZE = 25

export function EventList({
  events,
  issueCount,
  selectedEventId,
  onSelect,
}: {
  events: IssueEventSummary[]
  issueCount: number
  selectedEventId?: string
  onSelect: (id: string) => void
}) {
  const [page, setPage] = useState(0)
  const selected = selectedEventId
  if (!events.length) {
    return <p className="text-sm text-muted-foreground">No retained events.</p>
  }

  const total = events.length
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const safePage = Math.min(page, pageCount - 1)
  const slice = events.slice(safePage * PAGE_SIZE, (safePage + 1) * PAGE_SIZE)
  const from = safePage * PAGE_SIZE + 1
  const to = Math.min((safePage + 1) * PAGE_SIZE, total)

  return (
    <div className="grid gap-3">
      {issueCount > events.length ? (
        <p className="text-xs text-muted-foreground">
          Showing {events.length} of {issueCount} occurrences.
        </p>
      ) : (
        <p className="text-xs text-muted-foreground">{events.length} occurrences, newest first.</p>
      )}
      <ul className="divide-y divide-border rounded-lg border border-border bg-card">
        {slice.map((e) => (
          <li key={e.event_id}>
            <button
              type="button"
              onClick={() => onSelect(e.event_id)}
              className={cn(
                'flex w-full items-start justify-between gap-4 px-4 py-3 text-left hover:bg-muted/60',
                selected === e.event_id ? 'bg-muted/80' : '',
              )}
            >
              <div className="min-w-0">
                <p className="font-mono text-xs text-muted-foreground">{e.event_id}</p>
                <p className="mt-1 text-sm">{formatWhen(e.timestamp)}</p>
                <div className="mt-1.5 flex flex-wrap gap-1.5">
                  {sortedTags(e.tags).map(([k, v]) => (
                    <Badge key={k} kind={k}>
                      {v}
                    </Badge>
                  ))}
                  {e.platform && !e.tags?.platform ? <Badge kind="platform">{e.platform}</Badge> : null}
                </div>
                {e.in_app_frame ? (
                  <p className="mt-1 truncate font-mono text-xs text-muted-foreground">{e.in_app_frame}</p>
                ) : null}
              </div>
            </button>
          </li>
        ))}
      </ul>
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

function sortedTags(tags: Record<string, string> | undefined) {
  return Object.entries(tags ?? {}).sort(([a], [b]) => a.localeCompare(b))
}
