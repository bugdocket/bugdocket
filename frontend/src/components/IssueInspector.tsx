import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ArrowUpRight } from 'lucide-react'
import { CornerMark } from '@/components/CornerMark'
import { seenCountLabel, seenReleaseSuffix, shortCulprit } from '@/components/issue/summary'
import { Button } from '@/components/ui/button'
import { StatusPill } from '@/components/StatusPill'
import { IssueActions } from '@/components/IssueActions'
import { api, type Issue } from '@/lib/api'
import { errorMessage } from '@/lib/errors'
import { formatWhen } from '@/lib/time'

function linearIdentifier(url: string) {
  const match = /\/issue\/([A-Za-z0-9]+-\d+)/.exec(url)
  return match?.[1] ?? 'Linear'
}

export function IssueInspector({ issue, fromProject }: { issue: Issue; fromProject?: string }) {
  const navigate = useNavigate()
  const preview = useQuery({
    queryKey: ['issue', issue.public_id, 'event-preview'],
    queryFn: () => api.issueEventPreview(issue.public_id),
  })
  const people = useQuery({ queryKey: ['users'], queryFn: api.users })

  const event = preview.data
  const ex = event?.exceptions?.[0]
  const frames = ex?.frames?.filter((f) => f.filename || f.abs_path).slice(-2) ?? []
  const culprit = issue.culprit || event?.culprit
  const assignee = issue.assignee_id ? people.data?.find((u) => u.id === issue.assignee_id) : undefined
  const assigneeName = assignee?.name.trim() || assignee?.email
  const inApp = event?.in_app_frame

  return (
    <aside className="relative hidden w-72 shrink-0 rounded-lg border border-border bg-card p-3 md:block">
      <CornerMark />
      <p className="font-mono text-xs text-accent">{issue.public_id}</p>
      <h2 className="mt-1 text-sm font-semibold tracking-tight">{issue.title}</h2>
      {culprit ? <p className="mt-1 truncate text-xs text-muted-foreground">{shortCulprit(culprit).display}</p> : null}
      {issue.linear_issue_url ? (
        <a
          href={issue.linear_issue_url}
          target="_blank"
          rel="noreferrer"
          className="mt-1 inline-block text-xs text-muted-foreground hover:underline"
        >
          Linear · {linearIdentifier(issue.linear_issue_url)}
        </a>
      ) : null}
      <div className="mt-2 flex flex-wrap items-center gap-1.5">
        <StatusPill status={issue.status} />
        {issue.last_environment ? (
          <span className="rounded-full border border-primary bg-navy-wash px-2 py-0.5 text-xs text-primary">
            {issue.last_environment}
          </span>
        ) : null}
      </div>
      <p className="mt-2 text-xs text-muted-foreground">
        {seenCountLabel(issue.count)}
        {seenReleaseSuffix(issue.count, issue.count_in_current_release, issue.last_release, false)}
      </p>
      <p className="mt-1 text-xs text-muted-foreground">First seen {formatWhen(issue.first_seen)}</p>
      <p className="text-xs text-muted-foreground">Last seen {formatWhen(issue.last_seen)}</p>
      {assigneeName ? <p className="mt-1 text-xs text-muted-foreground">Assigned to {assigneeName}</p> : null}
      {preview.isError ? (
        <p className="mt-3 text-xs text-destructive">{errorMessage(preview.error, 'Could not load the event preview. Try again.')}</p>
      ) : ex || inApp ? (
        <pre className="mt-3 overflow-auto rounded-md border border-border bg-background p-2 font-mono text-[11px] leading-snug">
          {ex ? (
            <>
              {ex.type}
              {ex.value ? `: ${ex.value}` : ''}
              {frames.map((f) => `\n  ${f.filename ?? f.abs_path}${f.lineno != null ? `, line ${f.lineno}` : ''}`).join('')}
            </>
          ) : (
            inApp
          )}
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
