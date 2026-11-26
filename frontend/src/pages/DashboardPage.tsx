import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { DataTable } from '@/components/DataTable'
import { PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { Card } from '@/components/ui/card'
import { api, type Dashboard, type DashboardProject } from '@/lib/api'
import { cn } from '@/lib/utils'

export function DashboardPage() {
  const dash = useQuery({ queryKey: ['dashboard'], queryFn: api.dashboard })
  const d = dash.data

  return (
    <Shell>
      <PageToolbar
        title="Dashboard"
        description="Windows are UTC."
        onRefresh={() => dash.refetch()}
        refreshing={dash.isFetching}
      />
      {dash.isLoading || !d ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : (
        <DashboardBody data={d} />
      )}
    </Shell>
  )
}

function DashboardBody({ data }: { data: Dashboard }) {
  const navigate = useNavigate()
  return (
    <div className="grid gap-8">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
        <StatCard label="Open" value={data.open} unit="issues" to="/issues" />
        <StatCard
          label="Unassigned"
          value={data.unassigned_assignee}
          unit="issues"
          to="/issues"
          search={{ assignee: 'unassigned' }}
        />
        <StatCard
          label="No project"
          value={data.unassigned_project}
          unit="issues"
          to="/issues"
          search={{ project: 'unassigned' }}
        />
        <StatCard label="New today" value={data.new_today} unit="issues" />
        <StatCard label="Regressed" value={data.regressed} unit="issues" />
      </div>
      <div className="grid gap-3 sm:grid-cols-3">
        <StatCard label="Today" value={data.ingested.today} unit="events" />
        <StatCard label="This week" value={data.ingested.this_week} unit="events" />
        <StatCard label="This month" value={data.ingested.this_month} unit="events" />
      </div>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
        <section className="grid min-w-0 gap-3">
          <h2 className="text-sm font-medium">By project</h2>
          <DataTable
            rows={data.projects}
            empty="No issues yet."
            rowKey={(p) => p.key ?? 'unassigned'}
            onRowClick={(p) => {
              if (p.key) navigate({ to: '/projects/$key', params: { key: p.key } })
              else navigate({ to: '/issues', search: { project: 'unassigned' } })
            }}
            columns={[
              {
                header: 'Project',
                cell: (p) => (
                  <span className="flex min-w-0 items-baseline gap-2">
                    {p.key ? <span className="font-mono text-xs text-primary">{p.key}</span> : null}
                    <span className="truncate">{p.name}</span>
                  </span>
                ),
              },
              {
                header: 'Total',
                className: 'w-16 text-right',
                cell: (p) => <span className="tabular-nums">{projectTotal(p).toLocaleString()}</span>,
              },
              {
                header: 'Status',
                cell: (p) => <StatusBreakdown project={p} />,
              },
            ]}
          />
        </section>
        <section className="grid min-w-0 gap-3">
          <h2 className="text-sm font-medium">Assigned (open)</h2>
          <DataTable
            rows={data.assignees}
            empty="No issues yet."
            rowKey={(a) => a.id ?? 'unassigned'}
            onRowClick={(a) => {
              navigate({
                to: '/issues',
                search: { assignee: a.id ?? 'unassigned' },
              })
            }}
            columns={[
              {
                header: 'Person',
                cell: (a) => <span className="truncate">{a.name.trim() || a.email || 'Unassigned'}</span>,
              },
              {
                header: 'Open',
                className: 'w-16 text-right',
                cell: (a) => <span className="tabular-nums">{a.count.toLocaleString()}</span>,
              },
            ]}
          />
        </section>
      </div>
    </div>
  )
}

function StatCard({
  label,
  value,
  unit,
  to,
  search,
}: {
  label: string
  value: number
  unit: string
  to?: '/issues'
  search?: { project?: string; assignee?: string }
}) {
  const inner = (
    <>
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="text-2xl font-semibold tracking-tight tabular-nums">{value.toLocaleString()}</p>
      <p className="text-xs text-muted-foreground">{unit}</p>
    </>
  )
  const box = 'grid gap-1 p-4'
  if (!to) {
    return <Card className={box}>{inner}</Card>
  }
  return (
    <Card className="p-0">
      <Link
        to={to}
        search={search}
        className={cn(box, 'rounded-lg hover:bg-muted/50')}
        aria-label={`${label}: ${value.toLocaleString()} ${unit}`}
      >
        {inner}
      </Link>
    </Card>
  )
}

function projectTotal(p: DashboardProject) {
  return p.open + p.muted + p.resolved
}

function StatusBreakdown({ project }: { project: DashboardProject }) {
  const total = projectTotal(project)
  return (
    <div className="grid min-w-40 gap-1">
      <div className="flex h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden>
        <StatusSeg className="bg-open" value={project.open} total={total} />
        <StatusSeg className="bg-muted-foreground/40" value={project.muted} total={total} />
        <StatusSeg className="bg-ok" value={project.resolved} total={total} />
      </div>
      <p className="text-xs text-muted-foreground">
        {project.open} open · {project.muted} muted · {project.resolved} resolved
      </p>
    </div>
  )
}

function StatusSeg({ className, value, total }: { className: string; value: number; total: number }) {
  if (!value || !total) return null
  return <div className={className} style={{ width: `${(value / total) * 100}%` }} />
}
