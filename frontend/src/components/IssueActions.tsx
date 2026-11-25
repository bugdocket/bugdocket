import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { SelectBox } from '@/components/Field'
import { api, type Issue, type IssueActionRequest, type Person } from '@/lib/api'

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
  const assignees = useQuery({
    queryKey: ['issue-assignees', issue.public_id],
    queryFn: () => api.issueAssignees(issue.public_id),
  })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const act = useMutation({
    mutationFn: (body: IssueActionRequest) => api.issueAction(issue.public_id, body),
    onSuccess: (next) => {
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
      qc.invalidateQueries({ queryKey: ['issue-detail'] })
      qc.invalidateQueries({ queryKey: ['issue-assignees'] })
      if (next.public_id !== issue.public_id) onMoved?.(next)
    },
  })

  const pending = act.isPending

  return (
    <div className="flex flex-wrap items-end gap-2">
      <SelectBox
        aria-label="Assignee"
        className="w-44"
        value={issue.assignee_id ?? ''}
        disabled={pending}
        onValueChange={(v) => {
          const next = v || null
          if (next === (issue.assignee_id ?? null)) return
          act.mutate({ action: 'assign', assignee_id: next })
        }}
        options={assigneeOptions(issue, assignees.data)}
      />
      <SelectBox
        aria-label="Project"
        className="w-44"
        value={issue.project_id ?? ''}
        disabled={pending}
        onValueChange={(v) => {
          const next = v || null
          if (next === (issue.project_id ?? null)) return
          act.mutate({ action: 'move', project_id: next })
        }}
        options={[
          { value: '', label: 'Unassigned' },
          ...(projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` })),
        ]}
      />
      {issue.status !== 'resolved' ? (
        <Button size="sm" onClick={() => act.mutate({ action: 'resolve' })} disabled={pending}>
          Resolve
        </Button>
      ) : (
        <Button size="sm" variant="secondary" onClick={() => act.mutate({ action: 'unresolve' })} disabled={pending}>
          Unresolve
        </Button>
      )}
      {issue.status !== 'muted' ? (
        <Button size="sm" variant="outline" onClick={() => act.mutate({ action: 'mute' })} disabled={pending}>
          Mute
        </Button>
      ) : (
        <Button size="sm" variant="outline" onClick={() => act.mutate({ action: 'unmute' })} disabled={pending}>
          Unmute
        </Button>
      )}
    </div>
  )
}
