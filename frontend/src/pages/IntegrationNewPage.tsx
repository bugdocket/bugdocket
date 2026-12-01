import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { api } from '@/lib/api'
import { linearAdded } from '@/pages/IntegrationsPage'

const upcoming = [
  { id: 'jira', name: 'Jira' },
  { id: 'github', name: 'GitHub' },
]

export function IntegrationNewPage() {
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const added = linearAdded(org.data?.linear_api_key)

  return (
    <div>
      <SettingsBreadcrumb crumbs={[{ label: 'Integrations', to: '/settings/integrations' }, { label: 'New' }]} />
      <h1 className="mb-6 text-xl font-semibold tracking-tight">New</h1>
      <Card className="grid gap-3">
        <button
          type="button"
          aria-label={added ? 'Linear already added' : 'Add Linear'}
          disabled={added}
          className="rounded-md border border-border px-3 py-2 text-left text-sm hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
          onClick={() => navigate({ to: '/settings/integrations/linear' })}
        >
          <span className="block font-medium">Linear</span>
          <span className="block text-xs text-muted-foreground">
            {added
              ? 'Already added'
              : 'File a bugdocket issue into a Linear team. Uses a personal API key.'}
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
          onClick={() => navigate({ to: '/settings/integrations' })}
        >
          Cancel
        </Button>
      </Card>
    </div>
  )
}
