import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { api } from '@/lib/api'
import { slackAdded } from '@/pages/NotificationsPage'

const upcoming = [
  { id: 'email', name: 'Email' },
  { id: 'teams', name: 'Microsoft Teams' },
]

export function NotificationNewPage() {
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const added = slackAdded(org.data?.slack_bot_token)

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Notifications', to: '/settings/notifications' }, { label: 'New' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New</h1>
      <Card className="grid gap-3">
        <button
          type="button"
          aria-label={added ? 'Slack already added' : 'Add Slack'}
          disabled={added}
          className="rounded-md border border-border px-3 py-2 text-left text-sm hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
          onClick={() => navigate({ to: '/settings/notifications/slack' })}
        >
          <span className="block font-medium">Slack</span>
          <span className="block text-xs text-muted-foreground">
            {added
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
        <Button
          type="button"
          variant="outline"
          className="w-fit"
          onClick={() => navigate({ to: '/settings/notifications' })}
        >
          Cancel
        </Button>
      </Card>
    </div>
  )
}
