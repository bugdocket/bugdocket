import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { Pencil } from 'lucide-react'
import { CardList, ListRow } from '@/components/CardList'
import { ActionsMenu } from '@/components/PageToolbar'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function ProjectIntegrationsPage({ projectKey }: { projectKey: string }) {
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const project = projects.data?.find((p) => p.key === projectKey)
  const trackers = [{ id: 'linear', name: 'Linear', project: project?.linear_project_name }]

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
      <h2 className="mt-3 mb-1 text-lg font-semibold tracking-tight">Integrations</h2>
      <p className="mb-4 text-sm text-muted-foreground">
        Map this project to an issue tracker. Linear is available now; more trackers can land here later.
      </p>
      <CardList
        rows={trackers}
        loading={projects.isLoading}
        empty="No issue trackers."
        rowKey={(s) => s.id}
        render={(s) => <LinearRow projectKey={projectKey} project={s.project} />}
      />
    </div>
  )
}

function LinearRow({ projectKey, project }: { projectKey: string; project?: string | null }) {
  const navigate = useNavigate()
  function open() {
    navigate({ to: '/projects/$key/detail/integrations/linear', params: { key: projectKey } })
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
        <span className="block truncate text-xs text-muted-foreground">{project?.trim() || 'Not mapped'}</span>
      </span>
    </ListRow>
  )
}
