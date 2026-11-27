import type { IssueEventSummary } from '@/lib/api'
import { formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'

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
  const selected = selectedEventId
  if (!events.length) {
    return <p className="text-sm text-muted-foreground">No retained events.</p>
  }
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
        {events.map((e) => (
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
    </div>
  )
}

function sortedTags(tags: Record<string, string> | undefined) {
  return Object.entries(tags ?? {}).sort(([a], [b]) => a.localeCompare(b))
}
