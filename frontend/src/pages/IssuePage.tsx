import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useRouterState } from '@tanstack/react-router'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { ContextBreakdown } from '@/components/issue/ContextBreakdown'
import { contextSummary } from '@/components/issue/context'
import { EventDetails } from '@/components/issue/EventDetails'
import { seenCountLabel, seenReleaseSuffix, shortCulprit } from '@/components/issue/summary'
import { EventList } from '@/components/issue/EventList'
import { GroupingPanel } from '@/components/issue/GroupingPanel'
import { IssueHistory } from '@/components/issue/IssueHistory'
import { TagBreakdown } from '@/components/issue/TagBreakdown'
import { IssueActions } from '@/components/IssueActions'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { api } from '@/lib/api'
import { Shell } from '@/components/Shell'

const eventTabs = [{ id: 'details', label: 'Event details' }] as const
const issueTabs = [
  { id: 'events', label: 'Event list' },
  { id: 'tags', label: 'Tags' },
  { id: 'grouping', label: 'Grouping' },
  { id: 'history', label: 'History' },
] as const

type Tab = (typeof eventTabs)[number]['id'] | (typeof issueTabs)[number]['id']

function linearIdentifier(url: string) {
  const match = /\/issue\/([A-Za-z0-9]+-\d+)/.exec(url)
  return match?.[1] ?? 'Linear'
}

function TabGroup({ label, tabs }: { label: string; tabs: readonly { id: Tab; label: string }[] }) {
  return (
    <div role="presentation" className="flex flex-col gap-1">
      <span className="px-1.5 text-xs text-muted-foreground">{label}</span>
      <div role="presentation" className="flex gap-1">
        {tabs.map((t) => (
          <TabsTrigger key={t.id} value={t.id} className="rounded-none">
            {t.label}
          </TabsTrigger>
        ))}
      </div>
    </div>
  )
}

export function IssuesBackLink({ from }: { from?: string }) {
  const className = 'text-sm text-muted-foreground hover:underline'
  if (from) {
    return (
      <Link to="/projects/$key" params={{ key: from }} className={className}>
        ← Issues
      </Link>
    )
  }
  return (
    <Link to="/issues" className={className}>
      ← Issues
    </Link>
  )
}

function PaneLoading() {
  return <p className="text-sm text-muted-foreground">Loading…</p>
}

function CulpritLine({ culprit }: { culprit: string }) {
  const { display, full, shortened } = shortCulprit(culprit)
  const ref = useRef<HTMLSpanElement>(null)
  const [overflows, setOverflows] = useState(false)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const measure = () => setOverflows(el.scrollWidth > el.clientWidth)
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [display])

  const showTip = shortened || overflows
  const text = (
    <span
      ref={ref}
      tabIndex={showTip ? 0 : undefined}
      className="mt-1 block max-w-2xl truncate text-sm text-muted-foreground"
    >
      {display}
    </span>
  )
  if (!showTip) return text
  return (
    <Tooltip>
      <TooltipTrigger asChild>{text}</TooltipTrigger>
      <TooltipContent className="max-w-sm break-all">{full}</TooltipContent>
    </Tooltip>
  )
}

const defaultLinearPollMs = 30_000

export function IssuePage({ id }: { id: string }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const from = useRouterState({ select: (s) => s.location.state.fromProject })
  const [tab, setTab] = useState<Tab>('details')
  const [eventId, setEventId] = useState<string | undefined>()
  const [focusKey, setFocusKey] = useState<string>()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const pollMs = boot.data?.linear_poll_interval_ms || defaultLinearPollMs

  const issueQ = useQuery({
    queryKey: ['issue', id],
    queryFn: () => api.issue(id),
    refetchInterval: pollMs,
  })
  const eventsQ = useQuery({ queryKey: ['issue', id, 'events'], queryFn: () => api.issueEvents(id) })
  const trendQ = useQuery({ queryKey: ['issue', id, 'trend'], queryFn: () => api.issueTrend(id) })
  const events = eventsQ.data ?? []
  const selectedId = eventId ?? events[0]?.event_id
  const eventQ = useQuery({
    queryKey: ['issue', id, 'event', selectedId ?? ''],
    queryFn: () => api.issueEvent(id, selectedId!),
    enabled: !!selectedId,
    placeholderData: keepPreviousData,
  })
  const contextQ = useQuery({ queryKey: ['issue', id, 'context'], queryFn: () => api.issueContext(id) })
  const tagsQ = useQuery({
    queryKey: ['issue', id, 'tags'],
    queryFn: () => api.issueTags(id),
    enabled: tab === 'tags',
  })
  const historyQ = useQuery({
    queryKey: ['issue', id, 'history'],
    queryFn: () => api.issueHistory(id),
    enabled: tab === 'history',
    refetchInterval: tab === 'history' ? pollMs : false,
  })
  const groupingQ = useQuery({
    queryKey: ['issue', id, 'grouping', selectedId ?? ''],
    queryFn: () => api.issueDetail(id, selectedId),
    enabled: tab === 'grouping',
  })

  useEffect(() => {
    void qc.invalidateQueries({ queryKey: ['issue', id, 'history'] })
  }, [qc, id, issueQ.dataUpdatedAt])

  if (issueQ.isLoading || eventsQ.isLoading || trendQ.isLoading) {
    return (
      <Shell>
        <PaneLoading />
      </Shell>
    )
  }
  if (issueQ.error || !issueQ.data || eventsQ.error || !eventsQ.data || trendQ.error || !trendQ.data) {
    return (
      <Shell>
        <p className="text-sm text-destructive">
          {issueQ.error?.message ?? eventsQ.error?.message ?? trendQ.error?.message ?? 'Not found'}
        </p>
      </Shell>
    )
  }

  const issue = issueQ.data
  const trend = trendQ.data
  const event = eventQ.data ?? null

  function selectEvent(eid: string) {
    setEventId(eid)
    setTab('details')
  }

  function selectDate(date: string) {
    const match = events.find((e) => e.timestamp.slice(0, 10) === date)
    if (match) selectEvent(match.event_id)
  }

  function jumpContext(key: string) {
    setTab('tags')
    setFocusKey(key)
  }

  const spreads = (contextQ.data ?? []).filter((g) => g.kind === 'spread')

  return (
    <Shell>
      <IssuesBackLink from={from} />
      <div className="mt-3 flex items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <p className="font-mono text-xs text-muted-foreground">{issue.public_id}</p>
          <h1 className="text-xl font-semibold tracking-tight [overflow-wrap:anywhere]">{issue.title}</h1>
          {issue.linear_issue_url ? (
            <a
              href={issue.linear_issue_url}
              target="_blank"
              rel="noreferrer"
              className="mt-1 inline-block text-sm text-muted-foreground hover:underline"
            >
              Linear · {linearIdentifier(issue.linear_issue_url)}
            </a>
          ) : null}
          {issue.culprit ? <CulpritLine culprit={issue.culprit} /> : null}
          <div className="mt-2 flex flex-wrap gap-1.5">
            {issue.team_name ? <Badge kind="Team">{issue.team_name}</Badge> : null}
            <Badge kind="Project">{issue.project_name ?? 'Unassigned'}</Badge>
            <Badge kind="Status">{issue.status}</Badge>
            {issue.last_environment ? <Badge kind="Environment">{issue.last_environment}</Badge> : null}
          </div>
        </div>
        <div className="shrink-0">
          <IssueActions
            issue={issue}
            onMoved={(next) =>
              navigate({
                to: '/issues/$id',
                params: { id: next.public_id },
                state: from ? { fromProject: from } : undefined,
              })
            }
            onDeleted={() => {
              if (from) navigate({ to: '/projects/$key', params: { key: from } })
              else navigate({ to: '/issues' })
            }}
          />
        </div>
      </div>
      <p className="mt-3 text-sm text-muted-foreground">
        {seenCountLabel(issue.count)}
        {spreads.map((g) => (
          <span key={g.key}>
            {' · '}
            <button type="button" className="underline underline-offset-2 hover:text-foreground" onClick={() => jumpContext(g.key)}>
              {contextSummary(g.key, g.distinct)}
            </button>
          </span>
        ))}
        {seenReleaseSuffix(issue.count, issue.count_in_current_release, issue.last_release, spreads.length > 0)}
      </p>

      <Tabs
        value={tab}
        onValueChange={(v) => {
          setFocusKey(undefined)
          setTab(v as Tab)
        }}
        className="mt-6 min-w-0 gap-0"
      >
        <TabsList variant="line" className="h-auto! w-full flex-wrap items-end justify-start gap-x-6 gap-y-3 rounded-none border-b border-border bg-transparent p-0">
          <TabGroup label="This event" tabs={eventTabs} />
          <TabGroup label="This issue" tabs={issueTabs} />
        </TabsList>
        <TabsContent value="details" className="mt-6 min-w-0">
          {selectedId && eventQ.isLoading && !eventQ.data ? (
            <PaneLoading />
          ) : (
            <EventDetails event={event} events={events} trend={trend} onSelectEvent={selectEvent} onSelectDate={selectDate} />
          )}
        </TabsContent>
        <TabsContent value="events" className="mt-6 min-w-0">
          <EventList events={events} issueCount={issue.count} selectedEventId={selectedId} onSelect={selectEvent} />
        </TabsContent>
        <TabsContent value="tags" className="mt-6 min-w-0">
          {tagsQ.isLoading ? (
            <PaneLoading />
          ) : (
            <div className="grid gap-8">
              <TagBreakdown tags={tagsQ.data ?? []} />
              <ContextBreakdown issueId={issue.public_id} context={contextQ.data ?? []} focusKey={focusKey} />
            </div>
          )}
        </TabsContent>
        <TabsContent value="grouping" className="mt-6 min-w-0">
          {groupingQ.isLoading || !groupingQ.data ? (
            groupingQ.error ? (
              <p className="text-sm text-destructive">{groupingQ.error.message}</p>
            ) : (
              <PaneLoading />
            )
          ) : (
            <GroupingPanel grouping={groupingQ.data.grouping} />
          )}
        </TabsContent>
        <TabsContent value="history" className="mt-6 min-w-0">
          {historyQ.isLoading ? (
            <PaneLoading />
          ) : (
            <IssueHistory issueId={issue.public_id} history={historyQ.data ?? []} />
          )}
        </TabsContent>
      </Tabs>
    </Shell>
  )
}
