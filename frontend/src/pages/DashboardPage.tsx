import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ArrowDown, ArrowUp, Minus } from 'lucide-react'
import { Bar, BarChart, CartesianGrid, XAxis } from 'recharts'
import { PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { StatusPill } from '@/components/StatusPill'
import { UserAvatar } from '@/components/UserAvatar'
import { Badge } from '@/components/ui/badge'
import { Card } from '@/components/ui/card'
import { ChartContainer, ChartTooltip, ChartTooltipContent, type ChartConfig } from '@/components/ui/chart'
import { Button } from '@/components/ui/button'
import { api, type Dashboard, type DashboardAssignee, type DashboardProject, type TrendBucket } from '@/lib/api'
import { errorMessage } from '@/lib/errors'
import { formatDay } from '@/lib/time'
import { cn } from '@/lib/utils'

const ingestChartConfig = {
  count: { label: 'Events', color: 'var(--primary)' },
} satisfies ChartConfig

const dashRowClass =
  'grid min-h-16 w-full cursor-pointer items-center gap-3 border-b border-border px-3 py-2.5 text-left last:border-b-0 hover:bg-muted/50 focus-visible:bg-navy-wash focus-visible:outline-none'

export function DashboardPage() {
  const dash = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard })
  const d = dash.data

  return (
    <Shell>
      <PageToolbar title="Dashboard" onRefresh={() => dash.refetch()} refreshing={dash.isFetching} />
      {dash.isLoading ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : dash.isError || !d ? (
        <div className="grid gap-3">
          <p className="text-sm text-destructive">{errorMessage(dash.error, 'Could not load the dashboard. Try again.')}</p>
          <Button type="button" variant="outline" className="w-fit" onClick={() => void dash.refetch()}>
            Retry
          </Button>
        </div>
      ) : (
        <DashboardBody data={d} />
      )}
    </Shell>
  )
}

function DashboardBody({ data }: { data: Dashboard }) {
  return (
    <div className="grid gap-8">
      <section className="grid gap-3">
        <div>
          <h2 className="text-sm font-medium">Events ingested</h2>
          <p className="text-sm text-muted-foreground">Raw error samples received. Not unique issues.</p>
        </div>
        <div className="grid gap-3 sm:grid-cols-3">
          <IngestCard
            label="Today"
            value={data.ingested.today}
            prior={data.ingested.today_prev}
            priorLabel="yesterday"
          />
          <IngestCard
            label="This week"
            value={data.ingested.this_week}
            prior={data.ingested.this_week_prev}
            priorLabel="last week"
          />
          <IngestCard
            label="This month"
            value={data.ingested.this_month}
            prior={data.ingested.this_month_prev}
            priorLabel="last month"
          />
        </div>
        <IngestDailyChart days={data.ingested.daily ?? []} />
      </section>
      <section className="grid gap-3">
        <div>
          <h2 className="text-sm font-medium">Issues</h2>
          <p className="text-sm text-muted-foreground">Grouped work items. One issue can have many events.</p>
        </div>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
          <StatCard label="Open" value={data.open} to="/issues" />
          <StatCard
            label="Unassigned"
            value={data.unassigned_assignee}
            to="/issues"
            search={{ assignee: 'unassigned' }}
          />
          <StatCard
            label="No project"
            value={data.unassigned_project}
            to="/issues"
            search={{ project: 'unassigned' }}
          />
          <StatCard label="New today" value={data.new_today} />
          <StatCard label="Regressed" value={data.regressed} />
        </div>
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
          <ProjectList rows={data.projects} />
          <AssigneeList rows={data.assignees} />
        </div>
      </section>
    </div>
  )
}

function IngestCard({
  label,
  value,
  prior,
  priorLabel,
}: {
  label: string
  value: number
  prior: number
  priorLabel: string
}) {
  const { fill, pct, dir } = ingestCompare(value, prior)
  return (
    <Card className="grid gap-3 p-4">
      <p className="text-sm text-muted-foreground">{label}</p>
      <div className="grid gap-1">
        <p className="text-2xl font-semibold tracking-tight tabular-nums">{value.toLocaleString()}</p>
        <IngestDelta pct={pct} dir={dir} priorLabel={priorLabel} />
      </div>
      <div
        role="meter"
        aria-label={`${label} compared with ${priorLabel}`}
        aria-valuemin={0}
        aria-valuemax={Math.max(value, prior, 1)}
        aria-valuenow={value}
        className="h-2 overflow-hidden rounded-full bg-muted"
      >
        <div
          className={cn(
            'h-full rounded-full',
            dir === 'up' && 'bg-ok',
            dir === 'down' && 'bg-open',
            dir === 'flat' && 'bg-primary',
          )}
          style={{ width: `${fill}%` }}
        />
      </div>
      <p className="text-xs tabular-nums text-muted-foreground">
        {prior.toLocaleString()} {priorLabel}
      </p>
    </Card>
  )
}

function IngestDelta({
  pct,
  dir,
  priorLabel,
}: {
  pct: number | null
  dir: 'up' | 'down' | 'flat'
  priorLabel: string
}) {
  const Icon = dir === 'up' ? ArrowUp : dir === 'down' ? ArrowDown : Minus
  const label =
    dir === 'flat'
      ? `same as ${priorLabel}`
      : pct == null
        ? `${dir} from 0 ${priorLabel}`
        : `${dir} ${Math.abs(pct)}% vs ${priorLabel}`
  return (
    <span
      aria-label={label}
      className={cn(
        'inline-flex items-center gap-0.5 text-xs font-medium tabular-nums',
        dir === 'up' && 'text-ok',
        dir === 'down' && 'text-open',
        dir === 'flat' && 'text-muted-foreground',
      )}
    >
      <Icon className="size-3" aria-hidden />
      {pct == null ? (dir === 'flat' ? '0%' : null) : `${Math.abs(pct)}%`}
    </span>
  )
}

function IngestDailyChart({ days }: { days: TrendBucket[] }) {
  return (
    <Card className="grid gap-3 p-4">
      <p className="text-sm font-medium">Last 30 days</p>
      <ChartContainer
        config={ingestChartConfig}
        className="aspect-auto h-48 w-full"
        aria-label="Events ingested per day, last 30 days"
      >
        <BarChart data={days} margin={{ left: 4, right: 4, top: 8, bottom: 0 }}>
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey="date"
            tickLine={false}
            axisLine={false}
            minTickGap={28}
            padding={{ left: 8, right: 8 }}
            tickFormatter={(value) => formatDay(String(value))}
          />
          <ChartTooltip content={<ChartTooltipContent labelFormatter={(value) => formatDay(String(value))} />} />
          <Bar dataKey="count" fill="var(--color-count)" radius={[3, 3, 0, 0]} />
        </BarChart>
      </ChartContainer>
    </Card>
  )
}

function ingestCompare(value: number, prior: number) {
  const max = Math.max(value, prior)
  const fill = max === 0 ? 0 : (value / max) * 100
  if (prior === 0 && value === 0) return { fill, pct: 0, dir: 'flat' as const }
  if (prior === 0) return { fill, pct: null, dir: 'up' as const }
  const pct = Math.round(((value - prior) / prior) * 100)
  const dir = pct > 0 ? ('up' as const) : pct < 0 ? ('down' as const) : ('flat' as const)
  return { fill, pct, dir }
}

function StatCard({
  label,
  value,
  to,
  search,
}: {
  label: string
  value: number
  to?: '/issues'
  search?: { project?: string; assignee?: string }
}) {
  const navigate = useNavigate()
  const inner = (
    <>
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="text-2xl font-semibold tracking-tight tabular-nums">{value.toLocaleString()}</p>
    </>
  )
  const box = 'grid gap-1 p-4'
  if (!to) {
    return <Card className={box}>{inner}</Card>
  }
  return (
    <Card className="p-0">
      <button
        type="button"
        className={cn(box, 'w-full rounded-lg text-left hover:bg-muted/50')}
        aria-label={`${label}: ${value.toLocaleString()} issues`}
        onClick={() => navigate({ to, search })}
      >
        {inner}
      </button>
    </Card>
  )
}

function ProjectList({ rows }: { rows: DashboardProject[] }) {
  const navigate = useNavigate()
  if (!rows.length) return <EmptyList title="By project" />
  return (
    <div className="grid min-w-0 gap-3">
      <h3 className="text-sm font-medium">By project</h3>
      <div className="min-w-0 overflow-hidden rounded-lg border border-border bg-card">
        {rows.map((p) => {
          const total = projectTotal(p)
          return (
            <button
              key={p.key ?? 'unassigned'}
              type="button"
              aria-label={p.key ? `${p.key} ${p.name}` : p.name}
              onClick={() => {
                if (p.key) navigate({ to: '/projects/$key', params: { key: p.key } })
                else navigate({ to: '/issues', search: { project: 'unassigned' } })
              }}
              className={cn(dashRowClass, 'grid-cols-[4.5rem_minmax(0,1fr)_auto]')}
            >
              <span className="font-mono text-xs text-primary">{p.key ?? '—'}</span>
              <span className="min-w-0">
                <span className="block truncate text-sm font-medium">{p.name}</span>
                <span className="mt-0.5 flex min-h-6 flex-wrap items-center gap-1">
                  <StatusCount status="open" count={p.open} />
                  <StatusCount status="muted" count={p.muted} />
                  <StatusCount status="resolved" count={p.resolved} />
                  <StatusCount status="archived" count={p.archived} />
                </span>
              </span>
              <span
                className={cn(
                  'text-right text-xs tabular-nums',
                  p.open > 0 ? 'font-medium text-accent' : 'text-muted-foreground',
                )}
              >
                {total.toLocaleString()}
              </span>
            </button>
          )
        })}
      </div>
    </div>
  )
}

function AssigneeList({ rows }: { rows: DashboardAssignee[] }) {
  const navigate = useNavigate()
  if (!rows.length) return <EmptyList title="Assigned (open)" />
  return (
    <div className="grid min-w-0 gap-3">
      <h3 className="text-sm font-medium">Assigned (open issues)</h3>
      <div className="min-w-0 overflow-hidden rounded-lg border border-border bg-card">
        {rows.map((a) => (
          <button
            key={a.id ?? 'unassigned'}
            type="button"
            aria-label={a.name}
            onClick={() => navigate({ to: '/issues', search: { assignee: a.id ?? 'unassigned' } })}
            className={cn(dashRowClass, 'grid-cols-[1.75rem_minmax(0,1fr)_auto]')}
          >
            <UserAvatar
              name={a.name}
              email={a.email ?? undefined}
              hasAvatar={Boolean(a.has_avatar && a.id)}
              src={a.id ? `/api/users/${a.id}/avatar` : undefined}
              tone="page"
              className="size-6 text-[10px]"
            />
            <span className="min-w-0">
              <span className="block truncate text-sm font-medium">{a.name.trim() || a.email || 'Unassigned'}</span>
              <span className="mt-0.5 flex min-h-6 flex-wrap items-center gap-1">
                {(a.teams ?? []).map((team) => (
                  <Badge key={team} kind="Team">
                    {team}
                  </Badge>
                ))}
              </span>
            </span>
            <span
              className={cn(
                'text-right text-xs tabular-nums',
                a.count > 0 ? 'font-medium text-accent' : 'text-muted-foreground',
              )}
            >
              {a.count.toLocaleString()}
            </span>
          </button>
        ))}
      </div>
    </div>
  )
}

function StatusCount({ status, count }: { status: 'open' | 'muted' | 'resolved' | 'archived'; count: number }) {
  return (
    <span className="inline-flex items-center gap-1">
      <StatusPill status={status} />
      <span className="text-xs tabular-nums text-muted-foreground">{count}</span>
    </span>
  )
}

function EmptyList({ title }: { title: string }) {
  return (
    <div className="grid min-w-0 gap-3">
      <h3 className="text-sm font-medium">{title}</h3>
      <p className="text-sm text-muted-foreground">No issues yet.</p>
    </div>
  )
}

function projectTotal(p: DashboardProject) {
  return p.open + p.muted + p.resolved + p.archived
}
