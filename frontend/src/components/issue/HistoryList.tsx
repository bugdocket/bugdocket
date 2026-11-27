import type { HistoryEntry } from '@/lib/api'
import { formatWhen } from '@/lib/time'

const labels: Record<HistoryEntry['kind'], string> = {
  first_seen: 'First seen',
  resolved: 'Resolved',
  unresolved: 'Reopened',
  muted: 'Muted',
  unmuted: 'Unmuted',
  regression: 'Regressed',
  assigned: 'Assigned',
  unassigned: 'Unassigned',
  moved: 'Moved',
  archived: 'Archived',
  unarchived: 'Unarchived',
}

function detailStr(detail: HistoryEntry['detail'], key: string) {
  const v = detail?.[key]
  return typeof v === 'string' ? v : ''
}

export function historyLabel(h: HistoryEntry): string {
  const d = h.detail
  if (h.kind === 'assigned') {
    const who = detailStr(d, 'assignee_name').trim() || detailStr(d, 'assignee_email')
    return who ? `Assigned to ${who}` : labels.assigned
  }
  if (h.kind === 'muted') {
    if (d?.forever === true) return 'Muted forever'
    const until = detailStr(d, 'muted_until')
    return until ? `Muted until ${formatWhen(until)}` : labels.muted
  }
  if (h.kind === 'unmuted' && detailStr(d, 'reason') === 'expired') {
    return 'Mute expired'
  }
  if (h.kind === 'moved') {
    const from = detailStr(d, 'from_project_key') || 'Unassigned'
    const to = detailStr(d, 'to_project_key') || 'Unassigned'
    const fromId = detailStr(d, 'from_public_id')
    const toId = detailStr(d, 'to_public_id')
    if (fromId && toId && fromId !== toId) {
      return `Moved from ${from} to ${to} (${fromId} → ${toId})`
    }
    return `Moved from ${from} to ${to}`
  }
  return labels[h.kind]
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
            <p className="text-sm font-medium">{historyLabel(h)}</p>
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
