import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { Pencil } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu } from '@/components/PageToolbar'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function ProjectNotificationsPage({ projectKey }: { projectKey: string }) {
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const project = projects.data?.find((p) => p.key === projectKey)
  const services = [{ id: 'slack', name: 'Slack', channel: project?.slack_channel_id }]

  return (
    <div>
      <Link
        to="/projects/$key/detail"
        params={{ key: projectKey }}
        activeOptions={{ exact: true }}
        className="text-sm text-muted-foreground hover:underline"
      >
        ← {projectKey}
      </Link>
      <h2 className="mt-3 mb-1 text-lg font-semibold tracking-tight">Notifications</h2>
      <p className="mb-4 text-sm text-muted-foreground">
        Override organisation notification settings for this project. Slack is available now; more services can
        land here later.
      </p>
      <CardList
        rows={services}
        loading={projects.isLoading}
        empty="No notification services."
        rowKey={(s) => s.id}
        render={(s) => <SlackRow projectKey={projectKey} channel={s.channel} />}
      />
    </div>
  )
}

function SlackRow({ projectKey, channel }: { projectKey: string; channel?: string | null }) {
  const navigate = useNavigate()
  function open() {
    navigate({ to: '/projects/$key/detail/notifications/slack', params: { key: projectKey } })
  }
  return (
    <ListRow
      label="Slack"
      onOpen={open}
      actions={
        <ActionsMenu icon label="Slack actions">
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Configure
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">Slack</span>
        <span className="block truncate text-xs text-muted-foreground">
          {channel?.trim() || 'Using organisation default channel'}
        </span>
      </span>
    </ListRow>
  )
}
