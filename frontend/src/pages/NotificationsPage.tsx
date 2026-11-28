import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus } from 'lucide-react'
import { useState } from 'react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

const upcoming = [
  { id: 'email', name: 'Email' },
  { id: 'teams', name: 'Microsoft Teams' },
]

export function slackAdded(token?: string | null) {
  return Boolean(token?.trim())
}

export function NotificationsPage() {
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const [addOpen, setAddOpen] = useState(false)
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
        <Button type="button" onClick={() => setAddOpen(true)}>
          <Plus />
          Add service
        </Button>
      </div>
      <CardList
        rows={services}
        loading={org.isLoading}
        empty="No notification services yet. Add Slack to post to a channel."
        rowKey={(s) => s.id}
        render={(s) => <SlackServiceRow channel={s.channel} />}
      />
      <AddServiceDialog open={addOpen} onOpenChange={setAddOpen} slackAdded={added} />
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

function AddServiceDialog({
  open,
  onOpenChange,
  slackAdded,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  slackAdded: boolean
}) {
  const navigate = useNavigate()
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add a notification service</DialogTitle>
        </DialogHeader>
        <div className="grid gap-2">
          <button
            type="button"
            aria-label={slackAdded ? 'Slack already added' : 'Add Slack'}
            disabled={slackAdded}
            className="rounded-md border border-border px-3 py-2 text-left text-sm hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
            onClick={() => {
              onOpenChange(false)
              navigate({ to: '/settings/notifications/slack' })
            }}
          >
            <span className="block font-medium">Slack</span>
            <span className="block text-xs text-muted-foreground">
              {slackAdded
                ? 'Already added'
                : 'Post to a channel on new issues and regressions. Resolve and assign reply in the thread.'}
            </span>
          </button>
          <p className="pt-1 text-xs text-muted-foreground">Coming later</p>
          {upcoming.map((s) => (
            <div key={s.id} className="rounded-md border border-border px-3 py-2 text-sm opacity-50">
              <span className="block font-medium">{s.name}</span>
              <span className="block text-xs text-muted-foreground">Not available yet</span>
            </div>
          ))}
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
