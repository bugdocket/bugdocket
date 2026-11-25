import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, Outlet, useNavigate, useRouterState } from '@tanstack/react-router'
import { Archive, FolderOpen } from 'lucide-react'
import { ActionsMenu } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { Badge } from '@/components/ui/badge'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { api } from '@/lib/api'

export function ProjectSettingsLayout({ projectKey }: { projectKey: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const project = projects.data?.find((p) => p.key === projectKey)
  const owner = boot.data?.user?.role === 'owner'
  const identity = `/projects/${projectKey}/detail`
  const notifications = `/projects/${projectKey}/detail/notifications`
  const current = pathname.includes('/notifications') ? notifications : identity

  const archive = useMutation({
    mutationFn: () => api.archiveProject(project!.id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['projects'] })
      navigate({ to: '/projects' })
    },
  })

  if (projects.isLoading) {
    return (
      <Shell>
        <p className="text-sm text-muted-foreground">Loading…</p>
      </Shell>
    )
  }
  if (!project) {
    return (
      <Shell>
        <p className="text-sm text-destructive">Project not found.</p>
      </Shell>
    )
  }

  return (
    <Shell>
      <Link to="/projects" activeOptions={{ exact: true }} className="text-sm text-muted-foreground hover:underline">
        ← Projects
      </Link>
      <div className="mt-3 mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="flex flex-wrap items-baseline gap-2 text-xl font-semibold tracking-tight">
            <span className="font-mono">{project.key}</span>
            <span>{project.name}</span>
          </h1>
          <div className="mt-1.5 flex flex-wrap gap-1.5">
            <Badge kind="Team">{project.team_name}</Badge>
            {project.is_default ? <Badge kind="Default">yes</Badge> : null}
          </div>
        </div>
        <ActionsMenu>
          <DropdownMenuItem onSelect={() => navigate({ to: '/projects/$key', params: { key: project.key } })}>
            <FolderOpen />
            Open issues
          </DropdownMenuItem>
          {owner ? (
            <DropdownMenuItem
              variant="destructive"
              disabled={archive.isPending || project.is_default}
              onSelect={() => {
                if (
                  confirm(
                    `Archive ${project.key}? Its issues stay and become unassigned. Routing rules that send events here will be disabled.`,
                  )
                )
                  archive.mutate()
              }}
            >
              <Archive />
              Archive
            </DropdownMenuItem>
          ) : null}
        </ActionsMenu>
      </div>
      {archive.error ? <p className="mb-3 text-sm text-destructive">{archive.error.message}</p> : null}
      <Tabs
        value={current}
        onValueChange={(v) => {
          if (v.includes('/notifications')) {
            navigate({ to: '/projects/$key/detail/notifications', params: { key: projectKey } })
            return
          }
          navigate({ to: '/projects/$key/detail', params: { key: projectKey } })
        }}
        className="gap-0"
      >
        <TabsList variant="line" className="mb-6 h-auto w-full justify-start rounded-none border-b border-border bg-transparent p-0">
          <TabsTrigger value={identity} className="rounded-none">
            Project
          </TabsTrigger>
          <TabsTrigger value={notifications} className="rounded-none">
            Notifications
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <Outlet />
    </Shell>
  )
}
