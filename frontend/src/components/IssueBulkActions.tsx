import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Archive, ArchiveRestore, Bell, BellOff, CircleCheck, FolderKanban, ListX, RotateCcw, Trash2, User } from 'lucide-react'
import { useState } from 'react'
import {
  AssignPersonDialog,
  AssignProjectDialog,
  DeleteIssueDialog,
  MuteDialog,
} from '@/components/IssueActions'
import { ActionsMenu } from '@/components/PageToolbar'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem, DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { api, type Issue, type IssuePatch, type IssueBulkActionResult } from '@/lib/api'

const MAX_BULK_IDS = 100

type DialogKind = 'assign' | 'move' | 'mute' | 'delete' | null

function bulkError(result: IssueBulkActionResult) {
  if (!result.errors.length) return null
  const first = result.errors[0]
  if (result.errors.length === 1) return `${first.id}: ${first.error}`
  return `${result.errors.length} failed. ${first.id}: ${first.error}`
}

export function IssueBulkActions({
  issues,
  onApplied,
  onClear,
}: {
  issues: Issue[]
  onApplied: (result: IssueBulkActionResult) => void
  onClear: () => void
}) {
  const qc = useQueryClient()
  const [dialog, setDialog] = useState<DialogKind>(null)
  const ids = issues.map((i) => i.public_id)
  const act = useMutation({
    mutationFn: (body: IssuePatch) => api.patchIssues({ ids, ...body }),
    onSuccess: (result) => {
      setDialog(null)
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue'] })
      qc.invalidateQueries({ queryKey: ['issue-assignees'] })
      onApplied(result)
    },
  })
  const del = useMutation({
    mutationFn: () => api.deleteIssues(ids),
    onSuccess: (result) => {
      setDialog(null)
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue'] })
      onApplied(result)
    },
  })

  const pending = act.isPending || del.isPending
  const overCap = issues.length > MAX_BULK_IDS
  const blocked = pending || overCap
  const showResolve = issues.some((i) => i.status !== 'resolved')
  const showUnresolve = issues.some((i) => i.status === 'resolved')
  const showMute = issues.some((i) => i.status !== 'muted')
  const showUnmute = issues.some((i) => i.status === 'muted')
  const showArchive = issues.some((i) => i.status !== 'archived')
  const showUnarchive = issues.some((i) => i.status === 'archived')

  function openDialog(next: DialogKind) {
    act.reset()
    del.reset()
    setDialog(next)
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <p className="text-sm font-medium">
        {issues.length} selected
      </p>
      <ActionsMenu>
        {showResolve ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => act.mutate({ status: 'resolved' })}>
            <CircleCheck />
            Resolve
          </DropdownMenuItem>
        ) : null}
        {showUnresolve ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => act.mutate({ status: 'open' })}>
            <RotateCcw />
            Unresolve
          </DropdownMenuItem>
        ) : null}
        {showMute ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => openDialog('mute')}>
            <BellOff />
            Mute
          </DropdownMenuItem>
        ) : null}
        {showUnmute ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => act.mutate({ status: 'open' })}>
            <Bell />
            Unmute
          </DropdownMenuItem>
        ) : null}
        <DropdownMenuSeparator />
        <DropdownMenuItem disabled={blocked} onSelect={() => openDialog('assign')}>
          <User />
          Assign to person
        </DropdownMenuItem>
        <DropdownMenuItem disabled={blocked} onSelect={() => openDialog('move')}>
          <FolderKanban />
          Move to project
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        {showArchive ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => act.mutate({ status: 'archived' })}>
            <Archive />
            Archive
          </DropdownMenuItem>
        ) : null}
        {showUnarchive ? (
          <DropdownMenuItem disabled={blocked} onSelect={() => act.mutate({ status: 'open' })}>
            <ArchiveRestore />
            Unarchive
          </DropdownMenuItem>
        ) : null}
        <DropdownMenuItem
          variant="destructive"
          disabled={blocked}
          onSelect={() => openDialog('delete')}
        >
          <Trash2 />
          Delete
        </DropdownMenuItem>
      </ActionsMenu>
      <Button type="button" variant="outline" size="sm" onClick={onClear}>
        <ListX className="size-3.5" />
        Clear
      </Button>
      {overCap ? <p className="text-sm text-destructive">Select at most {MAX_BULK_IDS} issues</p> : null}
      {act.error ? <p className="text-sm text-destructive">{act.error.message}</p> : null}
      {del.error ? <p className="text-sm text-destructive">{del.error.message}</p> : null}
      <AssignPersonDialog
        issues={issues}
        open={dialog === 'assign'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('assign') : setDialog(null))}
        onConfirm={(assigneeId) => act.mutate({ assignee_id: assigneeId })}
      />
      <AssignProjectDialog
        issues={issues}
        open={dialog === 'move'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('move') : setDialog(null))}
        onConfirm={(projectId) => act.mutate({ project_id: projectId })}
      />
      <MuteDialog
        open={dialog === 'mute'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('mute') : setDialog(null))}
        onConfirm={(mutedUntil) => act.mutate({ status: 'muted', muted_until: mutedUntil })}
      />
      <DeleteIssueDialog
        open={dialog === 'delete'}
        pending={pending}
        error={del.error?.message}
        title={issues.length === 1 ? 'Delete issue?' : `Delete ${issues.length} issues?`}
        description="This permanently removes the selected issues and their events. Later matching errors become new issues. This cannot be undone."
        onOpenChange={(open) => (open ? openDialog('delete') : setDialog(null))}
        onConfirm={() => del.mutate()}
      />
    </div>
  )
}

export { bulkError }
