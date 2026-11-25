import type { HistoryEntry } from '@/lib/api'
import { formatWhen } from '@/lib/time'

const labels: Record<HistoryEntry['kind'], string> = {
  first_seen: 'First seen',
  resolved: 'Resolved',
  unresolved: 'Reopened',
  muted: 'Muted',
  unmuted: 'Unmuted',
  regression: 'Regressed',
}

export function HistoryList({ history }: { history: HistoryEntry[] }) {
  if (!history.length) {
    return <p className="text-sm text-muted-foreground">No history yet.</p>
  }
  return (
    <ol className="grid gap-0">
      {history.map((h) => (
        <li key={h.id} className="grid grid-cols-[1rem_1fr] gap-3">
          <div className="flex flex-col items-center">
            <span className="mt-1.5 size-2.5 rounded-full bg-primary" />
            <span className="w-px flex-1 bg-border" />
          </div>
          <div className="pb-5">
            <p className="text-sm font-medium">{labels[h.kind]}</p>
            <p className="text-xs text-muted-foreground">
              {formatWhen(h.created_at)}
              {h.actor_email ? ` · ${h.actor_email}` : ' · automatically'}
            </p>
          </div>
        </li>
      ))}
    </ol>
  )
}
