import { useState, type ReactNode } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { JsonTree } from '@/components/issue/JsonTree'
import { Stack } from '@/components/issue/Stack'
import { TrendChart } from '@/components/issue/TrendChart'
import type { IssueEventDetail, IssueEventSummary, TrendBucket } from '@/lib/api'
import { formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'

export function EventDetails({
  event,
  events,
  trend,
  onSelectEvent,
  onSelectDate,
}: {
  event: IssueEventDetail | null
  events: IssueEventSummary[]
  trend: TrendBucket[]
  onSelectEvent: (id: string) => void
  onSelectDate: (date: string) => void
}) {
  const idx = event ? events.findIndex((e) => e.event_id === event.event_id) : -1
  const newer: IssueEventSummary | undefined = idx > 0 ? events[idx - 1] : undefined
  const older: IssueEventSummary | undefined = idx >= 0 ? events[idx + 1] : undefined

  if (!event) {
    return <p className="text-sm text-muted-foreground">No retained events.</p>
  }

  const tagEntries = Object.entries(event.tags ?? {})

  return (
    <div className="grid min-w-0 gap-6">
      <Card className="min-w-0">
        <TrendChart trend={trend} onSelectDate={onSelectDate} />
      </Card>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="text-sm text-muted-foreground">
          <span className="font-mono text-xs">{event.event_id}</span>
          <span className="mx-2">·</span>
          {formatWhen(event.timestamp)}
          {event.platform ? (
            <>
              <span className="mx-2">·</span>
              {event.platform}
            </>
          ) : null}
        </div>
        <div className="flex gap-2">
          <Button size="sm" variant="outline" disabled={!newer} onClick={() => newer && onSelectEvent(newer.event_id)}>
            Newer
          </Button>
          <Button size="sm" variant="outline" disabled={!older} onClick={() => older && onSelectEvent(older.event_id)}>
            Older
          </Button>
        </div>
      </div>

      {event.exceptions?.length ? null : event.message ? (
        <Dump className="rounded-lg border border-border bg-card p-4 text-sm">{event.message}</Dump>
      ) : (
        <p className="text-sm text-muted-foreground">No stacktrace on this event.</p>
      )}

      <div
        data-testid="event-kv"
        className="grid min-w-0 items-stretch gap-4 md:grid-cols-2 [&>*:last-child:nth-child(odd)]:md:col-span-2"
      >
        <MetaCard title="Event">
          <Row k="environment" v={event.environment} />
          <Row k="release" v={event.release} />
          <Row k="level" v={event.level} />
          <Row k="handled" v={event.handled == null ? null : String(event.handled)} />
          <Row k="transaction" v={event.transaction} />
          <Row k="server" v={event.server_name} />
          <Row k="logger" v={event.logger} />
          <Row k="culprit" v={event.culprit} />
        </MetaCard>
        {event.user ? (
          <MetaCard title="User">
            <Row k="id" v={event.user.id} />
            <Row k="email" v={event.user.email} />
            <Row k="username" v={event.user.username} />
            <Row k="ip" v={event.user.ip_address} />
          </MetaCard>
        ) : null}
        {event.request ? (
          <MetaCard title="Request">
            <Row k="method" v={event.request.method} />
            <Row k="url" v={event.request.url} />
            <Row k="query" v={event.request.query_string} />
            {event.request.headers
              ? Object.entries(event.request.headers).map(([k, v]) => <Row key={k} k={k} v={v} />)
              : null}
          </MetaCard>
        ) : null}
        {event.extra && Object.keys(event.extra).length > 0 ? (
          <MetaCard title="Extra">
            {Object.entries(event.extra).map(([k, v]) => (
              <Row key={k} k={k} v={extraValue(v)} />
            ))}
          </MetaCard>
        ) : null}
      </div>

      {tagEntries.length ? (
        <Card className="min-w-0">
          <h2 className="mb-2 text-sm font-medium">Tags</h2>
          <div className="flex flex-wrap gap-1.5">
            {tagEntries.map(([k, v]) => (
              <Badge key={k} className="max-w-full min-w-0 whitespace-normal break-all">
                <span className="font-bold">{k}</span>={v}
              </Badge>
            ))}
          </div>
        </Card>
      ) : null}

      {event.contexts && Object.keys(event.contexts).length > 0 ? (
        <Card className="min-w-0">
          <h2 className="mb-2 text-sm font-medium">Contexts</h2>
          <div className="grid gap-4">
            {Object.entries(event.contexts).map(([name, ctx]) => (
              <section key={name}>
                <h3 className="mb-1.5 text-sm font-medium">{name}</h3>
                <ContextFields value={ctx} />
              </section>
            ))}
          </div>
        </Card>
      ) : null}
      {event.breadcrumbs?.length ? (
        <details className="min-w-0 rounded-lg border border-border bg-card p-4">
          <summary className="cursor-pointer text-sm font-medium">Breadcrumbs</summary>
          <ol className="mt-3 grid gap-2">
            {event.breadcrumbs.map((b, i) => (
              <li key={i} className="border-l-2 border-border pl-3 font-mono text-xs">
                <span className="text-muted-foreground">
                  {[b.timestamp, b.category, b.level, b.type].filter(Boolean).join(' · ')}
                </span>
                {b.message ? <div>{b.message}</div> : null}
                {b.data ? <Dump className="text-muted-foreground">{JSON.stringify(b.data)}</Dump> : null}
              </li>
            ))}
          </ol>
        </details>
      ) : null}

      {event.exceptions?.length ? (
        <StackTracePanel key={event.event_id} exceptions={event.exceptions} />
      ) : null}

      <details className="min-w-0 rounded-lg border border-border bg-card p-4">
        <summary className="cursor-pointer text-sm font-medium">Raw event</summary>
        <JsonTree key={event.event_id} className="mt-3" value={event.payload} />
      </details>
    </div>
  )
}

function StackTracePanel({ exceptions }: { exceptions: NonNullable<IssueEventDetail['exceptions']> }) {
  const [open, setOpen] = useState(true)
  return (
    <details
      className="min-w-0 rounded-lg border border-border bg-card p-4"
      open={open}
      onToggle={(e) => setOpen(e.currentTarget.open)}
    >
      <summary className="cursor-pointer text-sm font-medium">Stack trace</summary>
      {open ? (
        <div className="mt-3">
          <Stack exceptions={exceptions} />
        </div>
      ) : null}
    </details>
  )
}

function MetaCard({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card className="grid h-full min-w-0 gap-1.5">
      <h2 className="text-sm font-medium">{title}</h2>
      {children}
    </Card>
  )
}

function Dump({ children, className }: { children: string; className?: string }) {
  return (
    <pre className={cn('min-w-0 overflow-x-auto whitespace-pre-wrap break-all font-mono text-xs', className)}>
      {children}
    </pre>
  )
}

function extraValue(v: unknown) {
  if (v == null) return null
  if (typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean') return String(v)
  return JSON.stringify(v)
}

function ContextFields({ value }: { value: unknown }) {
  if (value != null && typeof value === 'object' && !Array.isArray(value)) {
    return Object.entries(value as Record<string, unknown>).map(([k, v]) => (
      <Row key={k} k={k} v={extraValue(v)} />
    ))
  }
  return <Row k="value" v={extraValue(value)} />
}

function Row({ k, v }: { k: string; v?: string | null }) {
  if (!v) return null
  return (
    <div className="grid grid-cols-[7rem_1fr] gap-2 text-sm">
      <dt className="text-muted-foreground">{k}</dt>
      <dd className="break-all font-mono text-xs">{v}</dd>
    </div>
  )
}
