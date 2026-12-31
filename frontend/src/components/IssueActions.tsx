import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Archive, ArchiveRestore, Bell, BellOff, CircleCheck, FolderKanban, RotateCcw, SquareArrowOutUpRight, SquarePen, Trash2, User } from 'lucide-react'
import { useEffect, useId, useState } from 'react'
import { Field, SelectBox } from '@/components/Field'
import { PersonLabel } from '@/components/UserAvatar'
import { ActionsMenu } from '@/components/PageToolbar'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem, DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { api, type DirectoryPerson, type Issue, type IssuePatch, type Person } from '@/lib/api'
import { muteChoices, mutedUntilISO, type MuteChoice, type MuteUnit } from '@/lib/mute'
import { LinearIssueDialog } from '@/components/LinearIssueDialog'

type DialogKind = 'assign' | 'move' | 'mute' | 'delete' | 'linear' | null

const linearReasons: Record<string, string> = {
  no_key: 'Add Linear under Integrations',
  no_team: 'Set a Linear team on the organisation or on this team',
  no_mapping: 'Map this project to a Linear project',
  pending: 'A Linear issue is already being filed for this one',
}

function personLabel(name: string, email: string) {
  const n = name.trim()
  return n || email
}

function personChoice(id: string, name: string, email: string, hasAvatar?: boolean) {
  return {
    value: id,
    label: personLabel(name, email) || 'Assigned',
    content: <PersonLabel id={id} name={name} email={email} hasAvatar={hasAvatar} />,
  }
}

function assigneeOptions(issues: Issue[], people: Person[] | undefined, users: DirectoryPerson[] | undefined) {
  const byId = new Map((users ?? []).map((u) => [u.id, u]))
  const opts = [
    { value: '', label: 'Unassigned', content: <PersonLabel /> },
    ...(people ?? []).map((p) => personChoice(p.id, p.name, p.email, byId.get(p.id)?.has_avatar)),
  ]
  for (const issue of issues) {
    if (issue.assignee_id && !opts.some((o) => o.value === issue.assignee_id)) {
      const u = byId.get(issue.assignee_id)
      opts.push(personChoice(issue.assignee_id, u?.name ?? '', u?.email ?? '', u?.has_avatar))
    }
  }
  return opts
}

export async function intersectAssignees(issues: Issue[]): Promise<Person[]> {
  const reps: Issue[] = []
  const seen = new Set<string>()
  for (const issue of issues) {
    const key = issue.project_id ?? 'unassigned'
    if (seen.has(key)) continue
    seen.add(key)
    reps.push(issue)
  }
  const lists = await Promise.all(reps.map((i) => api.issueAssignees(i.public_id)))
  if (!lists.length) return []
  let out = lists[0]
  for (const next of lists.slice(1)) {
    const ids = new Set(next.map((p) => p.id))
    out = out.filter((p) => ids.has(p.id))
  }
  return out
}

function sharedAssigneeId(issues: Issue[]) {
  if (!issues.length) return ''
  const first = issues[0].assignee_id ?? ''
  return issues.every((i) => (i.assignee_id ?? '') === first) ? first : ''
}

function sharedProjectId(issues: Issue[]) {
  if (!issues.length) return ''
  const first = issues[0].project_id ?? ''
  return issues.every((i) => (i.project_id ?? '') === first) ? first : ''
}

export function IssueActions({
  issue,
  onMoved,
  onDeleted,
  menuLabel,
  menuIcon,
}: {
  issue: Issue
  onMoved?: (next: Issue) => void
  onDeleted?: () => void
  menuLabel?: string
  menuIcon?: boolean
}) {
  const qc = useQueryClient()
  const [dialog, setDialog] = useState<DialogKind>(null)
  const act = useMutation({
    mutationFn: (body: IssuePatch) => api.patchIssue(issue.public_id, body),
    onSuccess: (next) => {
      setDialog(null)
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue'] })
      qc.invalidateQueries({ queryKey: ['issue-assignees'] })
      if (next.public_id !== issue.public_id) onMoved?.(next)
    },
  })
  const del = useMutation({
    mutationFn: () => api.deleteIssue(issue.public_id),
    onSuccess: () => {
      setDialog(null)
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue'] })
      onDeleted?.()
    },
  })

  const pending = act.isPending || del.isPending

  function openDialog(next: DialogKind) {
    act.reset()
    del.reset()
    setDialog(next)
  }

  return (
    <>
      <ActionsMenu label={menuLabel} icon={menuIcon}>
        {issue.status !== 'resolved' ? (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ status: 'resolved' })}>
            <CircleCheck />
            Resolve
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ status: 'open' })}>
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
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ status: 'open' })}>
            <Bell />
            Unmute
          </DropdownMenuItem>
        )}
        <DropdownMenuSeparator />
        <LinearMenuItem issue={issue} pending={pending} onCreate={() => openDialog('linear')} />
        <DropdownMenuItem disabled={pending} onSelect={() => openDialog('assign')}>
          <User />
          Assign to person
        </DropdownMenuItem>
        <DropdownMenuItem disabled={pending} onSelect={() => openDialog('move')}>
          <FolderKanban />
          Move to project
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        {issue.status !== 'archived' ? (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ status: 'archived' })}>
            <Archive />
            Archive
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem disabled={pending} onSelect={() => act.mutate({ status: 'open' })}>
            <ArchiveRestore />
            Unarchive
          </DropdownMenuItem>
        )}
        <DropdownMenuItem
          variant="destructive"
          disabled={pending}
          onSelect={() => openDialog('delete')}
        >
          <Trash2 />
          Delete
        </DropdownMenuItem>
      </ActionsMenu>
      <AssignPersonDialog
        issues={[issue]}
        open={dialog === 'assign'}
        pending={pending}
        error={act.error?.message}
        onOpenChange={(open) => (open ? openDialog('assign') : setDialog(null))}
        onConfirm={(assigneeId) => act.mutate({ assignee_id: assigneeId })}
      />
      <AssignProjectDialog
        issues={[issue]}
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
      <LinearIssueDialog
        issue={issue}
        open={dialog === 'linear'}
        onOpenChange={(open) => (open ? openDialog('linear') : setDialog(null))}
      />
      <DeleteIssueDialog
        open={dialog === 'delete'}
        pending={pending}
        error={del.error?.message}
        title="Delete issue?"
        description={`This permanently removes ${issue.public_id} and its events. A later matching error becomes a new issue. This cannot be undone.`}
        onOpenChange={(open) => (open ? openDialog('delete') : setDialog(null))}
        onConfirm={() => del.mutate()}
      />
    </>
  )
}

function LinearMenuItem({
  issue,
  pending,
  onCreate,
}: {
  issue: Issue
  pending: boolean
  onCreate: () => void
}) {
  if (issue.linear_issue_url) {
    return (
      <DropdownMenuItem asChild>
        <a href={issue.linear_issue_url} target="_blank" rel="noreferrer">
          <SquareArrowOutUpRight />
          Open in Linear
        </a>
      </DropdownMenuItem>
    )
  }
  if (!issue.linear_file || issue.linear_file === 'unassigned') return null
  if (issue.linear_file === 'ready') {
    return (
      <DropdownMenuItem disabled={pending} onSelect={onCreate}>
        <SquarePen />
        Create Linear issue
      </DropdownMenuItem>
    )
  }
  const reason = linearReasons[issue.linear_file] ?? 'Linear is not ready for this issue'
  return (
    <DropdownMenuItem disabled>
      <SquarePen />
      <span className="flex flex-col items-start">
        <span>Create Linear issue</span>
        <span className="text-xs font-normal text-muted-foreground">{reason}</span>
      </span>
    </DropdownMenuItem>
  )
}

export function AssignPersonDialog({
  issues,
  open,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  issues: Issue[]
  open: boolean
  pending: boolean
  error?: string
  onOpenChange: (open: boolean) => void
  onConfirm: (assigneeId: string | null) => void
}) {
  const idKey = issues
    .map((i) => i.public_id)
    .slice()
    .sort()
    .join(',')
  const people = useQuery({
    queryKey: ['issue-assignees', idKey],
    queryFn: () => intersectAssignees(issues),
    enabled: open && issues.length > 0,
  })
  const users = useQuery({ queryKey: ['users'], queryFn: api.users, enabled: open && issues.length > 0 })
  const initialAssignee = sharedAssigneeId(issues)
  const [assigneeId, setAssigneeId] = useState(initialAssignee)
  useEffect(() => {
    if (open) setAssigneeId(initialAssignee)
  }, [open, initialAssignee])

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
              options={assigneeOptions(issues, people.data, users.data)}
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

export function AssignProjectDialog({
  issues,
  open,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  issues: Issue[]
  open: boolean
  pending: boolean
  error?: string
  onOpenChange: (open: boolean) => void
  onConfirm: (projectId: string | null) => void
}) {
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects, enabled: open })
  const initialProject = sharedProjectId(issues)
  const [projectId, setProjectId] = useState(initialProject)
  useEffect(() => {
    if (open) setProjectId(initialProject)
  }, [open, initialProject])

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

export function MuteDialog({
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
  const durationName = useId()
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
                  name={durationName}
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

export function DeleteIssueDialog({
  open,
  pending,
  error,
  title,
  description,
  onOpenChange,
  onConfirm,
}: {
  open: boolean
  pending: boolean
  error?: string
  title: string
  description: string
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            onConfirm()
          }}
        >
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>{description}</DialogDescription>
          </DialogHeader>
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="destructive" disabled={pending}>
              Delete
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
