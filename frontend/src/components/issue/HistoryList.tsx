import { useState } from 'react'
import type { HistoryEntry } from '@/lib/api'
import { formatWhen } from '@/lib/time'
import { MarkdownEditor } from '@/components/MarkdownEditor'
import { MarkdownView } from '@/components/MarkdownView'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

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
  commented: 'Comment',
}

function detailStr(detail: HistoryEntry['detail'], key: string) {
  const v = detail?.[key]
  return typeof v === 'string' ? v : ''
}

export function historyLabel(h: HistoryEntry): string {
  const d = h.detail
  const fromLinear = detailStr(d, 'source') === 'linear'
  if (h.kind === 'assigned') {
    const who = detailStr(d, 'assignee_name').trim() || detailStr(d, 'assignee_email')
    const label = who ? `Assigned to ${who}` : labels.assigned
    return fromLinear ? `${label} from Linear` : label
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
  const label = labels[h.kind]
  return fromLinear ? `${label} from Linear` : label
}

function historyActor(h: HistoryEntry) {
  if (h.actor_email) return ` · ${h.actor_email}`
  if (detailStr(h.detail, 'source') === 'linear') return ' · Linear'
  return ' · automatically'
}

function historyKey(h: HistoryEntry) {
  return `${h.kind === 'commented' ? 'comment' : 'history'}-${h.id}`
}

function commentEdited(h: HistoryEntry) {
  return !!h.updated_at && h.updated_at !== h.created_at
}

export function HistoryList({
  history,
  onSave,
  onDelete,
  saving,
  deleting,
}: {
  history: HistoryEntry[]
  onSave?: (id: string, body: string) => Promise<void>
  onDelete?: (id: string) => Promise<void>
  saving?: boolean
  deleting?: boolean
}) {
  const [editingId, setEditingId] = useState<string>()
  const [draft, setDraft] = useState('')
  const [pendingDelete, setPendingDelete] = useState<HistoryEntry>()

  if (!history.length) {
    return <p className="text-sm text-muted-foreground">No history yet.</p>
  }
  return (
    <>
      <ol className="grid gap-0">
        {history.map((h) => (
          <li key={historyKey(h)} className="grid grid-cols-[1rem_1fr] gap-3">
            <div className="flex flex-col items-center">
              <span className="mt-1.5 size-2.5 rounded-full bg-primary" />
              <span className="w-px flex-1 bg-border" />
            </div>
            <div className="pb-5">
              {h.kind === 'commented' ? (
                <CommentBody
                  entry={h}
                  editing={editingId === h.id}
                  draft={draft}
                  saving={saving}
                  onDraft={setDraft}
                  onEdit={() => {
                    setEditingId(h.id)
                    setDraft(h.body ?? '')
                  }}
                  onCancel={() => setEditingId(undefined)}
                  onSave={async () => {
                    if (!onSave) return
                    await onSave(h.id, draft)
                    setEditingId(undefined)
                  }}
                  onDelete={() => setPendingDelete(h)}
                />
              ) : (
                <>
                  <p className="text-sm font-medium">{historyLabel(h)}</p>
                  <p className="text-xs text-muted-foreground">
                    {formatWhen(h.created_at)}
                    {historyActor(h)}
                  </p>
                </>
              )}
            </div>
          </li>
        ))}
      </ol>
      <Dialog open={!!pendingDelete} onOpenChange={(open) => !open && setPendingDelete(undefined)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete this comment?</DialogTitle>
            <DialogDescription>This cannot be undone.</DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setPendingDelete(undefined)}>
              Cancel
            </Button>
            <Button
              type="button"
              variant="destructive"
              disabled={deleting}
              onClick={async () => {
                if (!pendingDelete || !onDelete) return
                await onDelete(pendingDelete.id)
                setPendingDelete(undefined)
              }}
            >
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

function CommentBody({
  entry,
  editing,
  draft,
  saving,
  onDraft,
  onEdit,
  onCancel,
  onSave,
  onDelete,
}: {
  entry: HistoryEntry
  editing: boolean
  draft: string
  saving?: boolean
  onDraft: (value: string) => void
  onEdit: () => void
  onCancel: () => void
  onSave: () => Promise<void>
  onDelete: () => void
}) {
  return (
    <div className="grid gap-2">
      <p className="text-xs text-muted-foreground">
        {formatWhen(entry.created_at)}
        {entry.actor_email ? ` · ${entry.actor_email}` : ''}
        {commentEdited(entry) ? ' · edited' : ''}
      </p>
      {editing ? (
        <form
          className="grid gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            void onSave()
          }}
        >
          <MarkdownEditor value={draft} onChange={onDraft} label="Edit comment" />
          <div className="flex gap-2">
            <Button type="submit" size="sm" disabled={saving || !draft.trim()}>
              Save
            </Button>
            <Button type="button" size="sm" variant="outline" onClick={onCancel}>
              Cancel
            </Button>
          </div>
        </form>
      ) : (
        <MarkdownView value={entry.body ?? ''} />
      )}
      {!editing && (entry.can_edit || entry.can_delete) ? (
        <div className="flex gap-2">
          {entry.can_edit ? (
            <Button type="button" size="sm" variant="outline" onClick={onEdit}>
              Edit
            </Button>
          ) : null}
          {entry.can_delete ? (
            <Button type="button" size="sm" variant="outline" onClick={onDelete}>
              Delete
            </Button>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
