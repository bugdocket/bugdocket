import { useState, type ReactNode } from 'react'
import {
  Braces,
  ChartColumn,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  CircleAlert,
  Code,
  Globe,
  Layers,
  List,
  ListTree,
  MessageSquare,
  Tag,
  User,
  type LucideIcon,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { JsonTree } from '@/components/issue/JsonTree'
import { IssuePanel } from '@/components/issue/IssuePanel'
import { Stack } from '@/components/issue/Stack'
import { TrendChart } from '@/components/issue/TrendChart'
import type { IssueEventDetail, IssueEventSummary, TrendBucket } from '@/lib/api'
import { formatWhen } from '@/lib/time'
import { cn } from '@/lib/utils'

function EventNavButton({
  label,
  icon: Icon,
  disabled,
  onClick,
}: {
  label: string
  icon: LucideIcon
  disabled: boolean
  onClick: () => void
}) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="inline-flex">
          <Button type="button" size="icon" variant="outline" aria-label={label} disabled={disabled} onClick={onClick}>
            <Icon />
          </Button>
        </span>
      </TooltipTrigger>
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  )
}

export function EventDetails({
  event,
  events,
  trend,
  onSelectEvent,
  onSelectDate,
  showActivity = true,
}: {
  event: IssueEventDetail | null
  events: IssueEventSummary[]
  trend: TrendBucket[]
  onSelectEvent: (id: string) => void
  onSelectDate: (date: string) => void
  showActivity?: boolean
}) {
  const idx = event ? events.findIndex((e) => e.event_id === event.event_id) : -1
  const newest = events[0]
  const oldest = events.at(-1)
  const newer: IssueEventSummary | undefined = idx > 0 ? events[idx - 1] : undefined
  const older: IssueEventSummary | undefined = idx >= 0 ? events[idx + 1] : undefined

  if (!event) {
    return <p className="text-sm text-muted-foreground">No retained events.</p>
  }

  const tagEntries = Object.entries(event.tags ?? {})

  return (
    <div className="grid min-w-0 gap-6">
      {showActivity ? (
        <IssuePanel title="Activity" icon={ChartColumn}>
          <TrendChart trend={trend} onSelectDate={onSelectDate} />
        </IssuePanel>
      ) : null}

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
        {events.length > 1 && idx >= 0 ? (
          <div className="flex items-center gap-3">
            <p className="text-sm tabular-nums text-muted-foreground">
              {idx + 1} of {events.length}
            </p>
            <div className="flex gap-1">
              <EventNavButton
                label="Newest"
                icon={ChevronsLeft}
                disabled={!newest || idx === 0}
                onClick={() => newest && onSelectEvent(newest.event_id)}
              />
              <EventNavButton label="Newer" icon={ChevronLeft} disabled={!newer} onClick={() => newer && onSelectEvent(newer.event_id)} />
              <EventNavButton label="Older" icon={ChevronRight} disabled={!older} onClick={() => older && onSelectEvent(older.event_id)} />
              <EventNavButton
                label="Oldest"
                icon={ChevronsRight}
                disabled={!oldest || idx === events.length - 1}
                onClick={() => oldest && onSelectEvent(oldest.event_id)}
              />
            </div>
          </div>
        ) : null}
      </div>

      {event.exceptions?.length ? null : event.message ? (
        <IssuePanel title="Message" icon={MessageSquare}>
          <Dump>{event.message}</Dump>
        </IssuePanel>
      ) : (
        <p className="text-sm text-muted-foreground">No stacktrace on this event.</p>
      )}

      <div
        data-testid="event-kv"
        className="grid min-w-0 items-stretch gap-4 md:grid-cols-2 [&>*:last-child:nth-child(odd)]:md:col-span-2"
      >
        <IssuePanel title="Event" icon={CircleAlert}>
          <MetaRows>
            <Row k="environment" v={event.environment} />
            <Row k="release" v={event.release} />
            <Row k="level" v={event.level} />
            <Row k="handled" v={event.handled == null ? null : String(event.handled)} />
            <Row k="transaction" v={event.transaction} />
            <Row k="server" v={event.server_name} />
            <Row k="logger" v={event.logger} />
            <Row k="culprit" v={event.culprit} />
          </MetaRows>
        </IssuePanel>
        {event.user ? (
          <IssuePanel title="User" icon={User}>
            <MetaRows>
              <Row k="id" v={event.user.id} />
              <Row k="email" v={event.user.email} />
              <Row k="username" v={event.user.username} />
              <Row k="ip" v={event.user.ip_address} />
            </MetaRows>
          </IssuePanel>
        ) : null}
        {event.request ? (
          <IssuePanel title="Request" icon={Globe}>
            <MetaRows>
              <Row k="method" v={event.request.method} />
              <Row k="url" v={event.request.url} />
              <Row k="query" v={event.request.query_string} />
              {event.request.headers
                ? Object.entries(event.request.headers).map(([k, v]) => <Row key={k} k={k} v={v} />)
                : null}
            </MetaRows>
          </IssuePanel>
        ) : null}
        {event.extra && Object.keys(event.extra).length > 0 ? (
          <IssuePanel title="Extra" icon={Braces}>
            <MetaRows>
              {Object.entries(event.extra).map(([k, v]) => (
                <Row key={k} k={k} v={extraValue(v)} />
              ))}
            </MetaRows>
          </IssuePanel>
        ) : null}
      </div>

      {tagEntries.length ? (
        <IssuePanel title="Tags" icon={Tag}>
          <div className="flex flex-wrap gap-1.5">
            {tagEntries.map(([k, v]) => (
              <Badge key={k} className="max-w-full min-w-0 whitespace-normal break-all">
                <span className="font-bold">{k}</span>={v}
              </Badge>
            ))}
          </div>
        </IssuePanel>
      ) : null}

      {event.contexts && Object.keys(event.contexts).length > 0 ? (
        <IssuePanel title="Contexts" icon={Layers}>
          <div className="grid gap-4">
            {Object.entries(event.contexts).map(([name, ctx]) => (
              <section key={name}>
                <h3 className="mb-1.5 text-sm font-medium">{name}</h3>
                <ContextFields value={ctx} />
              </section>
            ))}
          </div>
        </IssuePanel>
      ) : null}
      {event.breadcrumbs?.length ? (
        <IssuePanel title="Breadcrumbs" icon={ListTree} collapsible corner={false}>
          <ol className="grid gap-2">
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
        </IssuePanel>
      ) : null}

      {event.exceptions?.length ? (
        <StackTracePanel key={event.event_id} eventId={event.event_id} exceptions={event.exceptions} />
      ) : null}

      <RawEventPanel eventId={event.event_id} payload={event.payload} />
    </div>
  )
}

function StackTracePanel({
  eventId,
  exceptions,
}: {
  eventId: string
  exceptions: NonNullable<IssueEventDetail['exceptions']>
}) {
  const [open, setOpen] = useState(false)
  return (
    <IssuePanel title="Stack trace" icon={List} collapsible open={open} onOpenChange={setOpen} corner={false}>
      {open ? <Stack key={eventId} exceptions={exceptions} /> : null}
    </IssuePanel>
  )
}

function RawEventPanel({ eventId, payload }: { eventId: string; payload: IssueEventDetail['payload'] }) {
  const [open, setOpen] = useState(false)
  return (
    <IssuePanel title="Raw event" icon={Code} collapsible open={open} onOpenChange={setOpen}>
      {open ? <JsonTree key={eventId} value={payload} /> : null}
    </IssuePanel>
  )
}

function MetaRows({ children }: { children: ReactNode }) {
  return <div className="grid gap-1.5">{children}</div>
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
