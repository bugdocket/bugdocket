import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function slackAdded(token?: string | null) {
  return Boolean(token?.trim())
}

export function NotificationsPage() {
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const added = slackAdded(org.data?.slack_bot_token)
  const services = added ? [{ id: 'slack', name: 'Slack', channel: org.data?.slack_channel_id }] : []

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Notifications' }]} />
      <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">Notification services</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Where bugdocket posts when issues are created or change. Add Slack now; more services can land here
            later.
          </p>
        </div>
        <Button type="button" onClick={() => navigate({ to: '/settings/notifications/new' })}>
          <Plus />
          Add service
        </Button>
      </div>
      <CardList
        rows={services}
        loading={org.isLoading}
        error={org.error}
        empty="No notification services yet. Add Slack to post to a channel."
        rowKey={(s) => s.id}
        render={(s) => <SlackServiceRow channel={s.channel} />}
      />
    </>
  )
}

function SlackServiceRow({ channel }: { channel?: string | null }) {
  const navigate = useNavigate()
  function open() {
    navigate({ to: '/settings/notifications/slack' })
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
        <span className="block truncate text-xs text-muted-foreground">{channel?.trim() || 'No default channel'}</span>
      </span>
    </ListRow>
  )
}
