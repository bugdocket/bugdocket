import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ArrowUpRight } from 'lucide-react'
import { CornerMark } from '@/components/CornerMark'
import { Button } from '@/components/ui/button'
import { StatusPill } from '@/components/StatusPill'
import { IssueActions } from '@/components/IssueActions'
import { api, type Issue } from '@/lib/api'
import { formatWhen } from '@/lib/time'

export function IssueInspector({ issue, fromProject }: { issue: Issue; fromProject?: string }) {
  const navigate = useNavigate()
  const preview = useQuery({
    queryKey: ['issue', issue.public_id, 'event-preview'],
    queryFn: () => api.issueEventPreview(issue.public_id),
  })

  const event = preview.data
  const ex = event?.exceptions?.[0]
  const frames = ex?.frames?.filter((f) => f.filename || f.abs_path).slice(-2) ?? []

  return (
    <aside className="relative hidden w-60 shrink-0 rounded-lg border border-border bg-card p-3 md:block">
      <CornerMark />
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
      <div className="mt-3 flex flex-wrap items-center gap-2">
        <Button
          size="sm"
          onClick={() =>
            navigate({
              to: '/issues/$id',
              params: { id: issue.public_id },
              state: fromProject ? { fromProject } : undefined,
            })
          }
        >
          <ArrowUpRight className="size-3.5" />
          Open issue
        </Button>
        <IssueActions
          issue={issue}
          onMoved={(next) =>
            navigate({
              to: '/issues/$id',
              params: { id: next.public_id },
              state: fromProject ? { fromProject } : undefined,
            })
          }
        />
      </div>
    </aside>
  )
}
