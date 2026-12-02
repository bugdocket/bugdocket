import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { EventDetails } from '@/components/issue/EventDetails'
import { Shell } from '@/components/Shell'
import { Badge } from '@/components/ui/badge'
import { api } from '@/lib/api'

export function EventPage({ eventId }: { eventId: string }) {
  const eventQ = useQuery({ queryKey: ['event', eventId], queryFn: () => api.event(eventId) })

  if (eventQ.isLoading) {
    return (
      <Shell>
        <p className="text-sm text-muted-foreground">Loading…</p>
      </Shell>
    )
  }
  if (eventQ.error || !eventQ.data) {
    return (
      <Shell>
        <p className="text-sm text-destructive">{eventQ.error?.message ?? 'Not found'}</p>
      </Shell>
    )
  }

  const event = eventQ.data
  return (
    <Shell>
      <Link to="/events" className="text-sm text-muted-foreground hover:underline">
        ← Events
      </Link>
      <div className="mt-3 min-w-0">
        <Link
          to="/issues/$id"
          params={{ id: event.issue_public_id }}
          className="font-mono text-xs text-primary hover:underline"
        >
          {event.issue_public_id}
        </Link>
        <h1 className="text-xl font-semibold tracking-tight [overflow-wrap:anywhere]">{event.issue_title}</h1>
        <div className="mt-2 flex flex-wrap gap-1.5">
          {event.team_name ? <Badge kind="Team">{event.team_name}</Badge> : null}
          <Badge kind="Project">{event.project_name ?? 'Unassigned'}</Badge>
          <Badge kind="Status">{event.issue_status}</Badge>
          {event.level ? <Badge kind="Level">{event.level}</Badge> : null}
          {event.environment ? <Badge kind="Environment">{event.environment}</Badge> : null}
        </div>
      </div>
      <div className="mt-6 min-w-0">
        <EventDetails
          event={event}
          events={[]}
          trend={[]}
          showActivity={false}
          onSelectEvent={() => {}}
          onSelectDate={() => {}}
        />
      </div>
    </Shell>
  )
}
