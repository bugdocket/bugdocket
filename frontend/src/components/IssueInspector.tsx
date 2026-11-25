import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { StatusPill } from '@/components/StatusPill'
import { api, type Issue, type IssueAction } from '@/lib/api'
import { formatWhen } from '@/lib/time'

export function IssueInspector({ issue, fromProject }: { issue: Issue; fromProject?: string }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const detail = useQuery({
    queryKey: ['issue-detail', issue.public_id],
    queryFn: () => api.issue(issue.public_id),
  })
  const act = useMutation({
    mutationFn: (action: IssueAction) => api.issueAction(issue.public_id, action),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['issue-detail', issue.public_id] })
      qc.invalidateQueries({ queryKey: ['issues'] })
      qc.invalidateQueries({ queryKey: ['projects'] })
    },
  })

  const event = detail.data?.event
  const ex = event?.exceptions?.[0]
  const frames = ex?.frames?.filter((f) => f.filename || f.abs_path).slice(-2) ?? []

  return (
    <aside className="hidden w-60 shrink-0 rounded-lg border border-border bg-card p-3 md:block">
      <p className="font-mono text-xs text-accent">{issue.public_id}</p>
      <h2 className="mt-1 text-sm font-semibold tracking-tight">{issue.title}</h2>
      <div className="mt-2 flex flex-wrap items-center gap-1.5">
        <StatusPill status={issue.status} />
        {issue.last_environment ? (
          <span className="rounded-full border border-primary bg-navy-wash px-2 py-0.5 text-xs text-primary">
            {issue.last_environment}
          </span>
        ) : null}
        <span className="text-xs font-medium text-accent">{issue.count} events</span>
      </div>
      <p className="mt-2 text-xs text-muted-foreground">{formatWhen(issue.last_seen)}</p>
      {ex ? (
        <pre className="mt-3 overflow-auto rounded-md border border-border bg-background p-2 font-mono text-[11px] leading-snug">
          {ex.type}
          {ex.value ? `: ${ex.value}` : ''}
          {frames.map((f) => `\n  ${f.filename ?? f.abs_path}${f.lineno != null ? `, line ${f.lineno}` : ''}`).join('')}
        </pre>
      ) : null}
      <div className="mt-3 flex flex-wrap gap-2">
        {issue.status !== 'resolved' ? (
          <Button size="sm" onClick={() => act.mutate('resolve')} disabled={act.isPending}>
            Resolve
          </Button>
        ) : (
          <Button size="sm" variant="secondary" onClick={() => act.mutate('unresolve')} disabled={act.isPending}>
            Unresolve
          </Button>
        )}
        {issue.status !== 'muted' ? (
          <Button size="sm" variant="outline" onClick={() => act.mutate('mute')} disabled={act.isPending}>
            Mute
          </Button>
        ) : (
          <Button size="sm" variant="outline" onClick={() => act.mutate('unmute')} disabled={act.isPending}>
            Unmute
          </Button>
        )}
      </div>
      <Button
        size="sm"
        variant="ghost"
        className="mt-2 px-0"
        onClick={() =>
          navigate({
            to: '/issues/$id',
            params: { id: issue.public_id },
            state: fromProject ? { fromProject } : undefined,
          })
        }
      >
        Open issue
      </Button>
    </aside>
  )
}
