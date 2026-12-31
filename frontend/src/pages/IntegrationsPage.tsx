import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Pencil, Plus } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu } from '@/components/PageToolbar'
import { SettingsBreadcrumb } from '@/components/SettingsBreadcrumb'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function linearAdded(key?: string | null) {
  return Boolean(key?.trim())
}

export function IntegrationsPage() {
  const navigate = useNavigate()
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const added = linearAdded(org.data?.linear_api_key)
  const trackers = added ? [{ id: 'linear', name: 'Linear', team: org.data?.linear_team_name }] : []

  return (
    <>
      <SettingsBreadcrumb crumbs={[{ label: 'Integrations' }]} />
      <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">Issue trackers</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Where bugdocket files an issue when you create one. Add Linear now; more trackers can land here later.
          </p>
        </div>
        <Button type="button" onClick={() => navigate({ to: '/settings/integrations/new' })}>
          <Plus />
          Add integration
        </Button>
      </div>
      <CardList
        rows={trackers}
        loading={org.isLoading}
        error={org.error}
        empty="No issue trackers yet. Add Linear to file an issue."
        rowKey={(s) => s.id}
        render={(s) => <LinearTrackerRow team={s.team} />}
      />
    </>
  )
}

function LinearTrackerRow({ team }: { team?: string | null }) {
  const navigate = useNavigate()
  function open() {
    navigate({ to: '/settings/integrations/linear' })
  }
  return (
    <ListRow
      label="Linear"
      onOpen={open}
      actions={
        <ActionsMenu icon label="Linear actions">
          <DropdownMenuItem onSelect={open}>
            <Pencil />
            Configure
          </DropdownMenuItem>
        </ActionsMenu>
      }
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">Linear</span>
        <span className="block truncate text-xs text-muted-foreground">{team?.trim() || 'No default team'}</span>
      </span>
    </ListRow>
  )
}
