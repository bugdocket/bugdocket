import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Bell, BellOff, CircleCheck, FolderKanban, RotateCcw, User } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { ActionsMenu } from '@/components/PageToolbar'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem, DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type Issue, type IssueActionRequest, type Person } from '@/lib/api'
import { muteChoices, mutedUntilISO, type MuteChoice, type MuteUnit } from '@/lib/mute'

type DialogKind = 'assign' | 'move' | 'mute' | null

function personLabel(name: string, email: string) {
  const n = name.trim()
  return n || email
}

function assigneeOptions(issue: Issue, people: Person[] | undefined) {
  const opts = [
    { value: '', label: 'Unassigned' },
    ...(people ?? []).map((p) => ({ value: p.id, label: personLabel(p.name, p.email) })),
  ]
  if (issue.assignee_id && !opts.some((o) => o.value === issue.assignee_id)) {
    opts.push({
      value: issue.assignee_id,
      label: personLabel(issue.assignee_name ?? '', issue.assignee_email ?? '') || 'Assigned',
    })
  }
  return opts
}

export function IssueActions({
  issue,
  onMoved,
}: {
  issue: Issue
  onMoved?: (next: Issue) => void
}) {
  const qc = useQueryClient()
  const [dialog, setDialog] = useState<DialogKind>(null)
  const act = useMutation({
    mutationFn: (body: IssueActionRequest) => api.issueAction(issue.public_id, body),
    onSuccess: (next) => {
      setDialog(null)
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue-detail'] })
      qc.invalidateQueries({ queryKey: ['issue-assignees'] })
      if (next.public_id !== issue.public_id) onMoved?.(next)
    },
  })

  const pending = act.isPending

  function openDialog(next: DialogKind) {
    act.reset()
    setDialog(next)
  }

  return (
    <>
      <ActionsMenu>
        {issue.status !== 'resolved' ? (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ action: 'resolve' })}>
            <CircleCheck />
            Resolve
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ action: 'unresolve' })}>
            <RotateCcw />
            Unresolve
          </DropdownMenuItem>
        )}
        {issue.status !== 'muted' ? (
          <DropdownMenuItem disabled={pending} onSelect={() => openDialog('mute')}>
            <BellOff />
            Mute
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ action: 'unmute' })}>
            <Bell />
            Unmute
          </DropdownMenuItem>
        )}
        <DropdownMenuSeparator />
        <DropdownMenuItem disabled={pending} onSelect={() => openDialog('assign')}>
          <User />
          Assign to person
        </DropdownMenuItem>
        <DropdownMenuItem disabled={pending} onSelect={() => openDialog('move')}>
          <FolderKanban />
          Move to project
        </DropdownMenuItem>
      </ActionsMenu>
      <AssignPersonDialog
        issue={issue}
        open={dialog === 'assign'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('assign') : setDialog(null))}
        onConfirm={(assigneeId) => act.mutate({ action: 'assign', assignee_id: assigneeId })}
      />
      <AssignProjectDialog
        issue={issue}
        open={dialog === 'move'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('move') : setDialog(null))}
        onConfirm={(projectId) => act.mutate({ action: 'move', project_id: projectId })}
      />
      <MuteDialog
        open={dialog === 'mute'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('mute') : setDialog(null))}
        onConfirm={(mutedUntil) => act.mutate({ action: 'mute', muted_until: mutedUntil })}
      />
    </>
  )
}

function AssignPersonDialog({
  issue,
  open,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  issue: Issue
  open: boolean
  pending: boolean
  error?: string
  onOpenChange: (open: boolean) => void
  onConfirm: (assigneeId: string | null) => void
}) {
  const people = useQuery({
    queryKey: ['issue-assignees', issue.public_id],
    queryFn: () => api.issueAssignees(issue.public_id),
    enabled: open,
  })
  const [assigneeId, setAssigneeId] = useState(issue.assignee_id ?? '')
  useEffect(() => {
    if (open) setAssigneeId(issue.assignee_id ?? '')
  }, [open, issue.assignee_id])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            onConfirm(assigneeId || null)
          }}
        >
          <DialogHeader>
            <DialogTitle>Assign to person</DialogTitle>
          </DialogHeader>
          <Field label="Person">
            <SelectBox
              aria-label="Person"
              value={assigneeId}
              onValueChange={setAssigneeId}
              options={assigneeOptions(issue, people.data)}
            />
          </Field>
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              Assign
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function AssignProjectDialog({
  issue,
  open,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  issue: Issue
  open: boolean
  pending: boolean
  error?: string
  onOpenChange: (open: boolean) => void
  onConfirm: (projectId: string | null) => void
}) {
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects, enabled: open })
  const [projectId, setProjectId] = useState(issue.project_id ?? '')
  useEffect(() => {
    if (open) setProjectId(issue.project_id ?? '')
  }, [open, issue.project_id])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            onConfirm(projectId || null)
          }}
        >
          <DialogHeader>
            <DialogTitle>Move to project</DialogTitle>
          </DialogHeader>
          <Field label="Project">
            <SelectBox
              aria-label="Project"
              value={projectId}
              onValueChange={setProjectId}
              options={[
                { value: '', label: 'Unassigned' },
                ...(projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` })),
              ]}
            />
          </Field>
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              Move
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function MuteDialog({
  open,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  open: boolean
  pending: boolean
  error?: string
  onOpenChange: (open: boolean) => void
  onConfirm: (mutedUntil: string | null) => void
}) {
  const [choice, setChoice] = useState<MuteChoice>('1d')
  const [amount, setAmount] = useState(2)
  const [unit, setUnit] = useState<MuteUnit>('days')
  useEffect(() => {
    if (open) {
      setChoice('1d')
      setAmount(2)
      setUnit('days')
    }
  }, [open])

  const until = mutedUntilISO(choice, amount, unit)
  const customInvalid = choice === 'custom' && until === null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (customInvalid) return
            onConfirm(until)
          }}
        >
          <DialogHeader>
            <DialogTitle>Mute issue</DialogTitle>
          </DialogHeader>
          <fieldset className="grid gap-1.5">
            <legend className="text-sm font-medium">Duration</legend>
            {muteChoices.map((p) => (
              <label key={p.id} className="flex items-center gap-2 text-sm">
                <input
                  type="radio"
                  name="mute-duration"
                  value={p.id}
                  checked={choice === p.id}
                  onChange={() => setChoice(p.id)}
                />
                {p.label}
              </label>
            ))}
          </fieldset>
          {choice === 'custom' ? (
            <div className="grid grid-cols-[1fr_8rem] gap-2">
              <Field label="Amount">
                <Input
                  type="number"
                  min={1}
                  step={1}
                  aria-label="Amount"
                  value={Number.isFinite(amount) ? amount : ''}
                  onChange={(e) => setAmount(e.target.valueAsNumber)}
                />
              </Field>
              <Field label="Unit">
                <SelectBox
                  aria-label="Unit"
                  value={unit}
                  onValueChange={(v) => setUnit(v as MuteUnit)}
                  options={[
                    { value: 'hours', label: 'Hours' },
                    { value: 'days', label: 'Days' },
                    { value: 'weeks', label: 'Weeks' },
                  ]}
                />
              </Field>
            </div>
          ) : null}
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={pending || customInvalid}>
              Mute
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
