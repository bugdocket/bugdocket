import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { FolderKanban } from 'lucide-react'
import { useState } from 'react'
import { IssueList } from '@/components/IssueList'
import { PageToolbar } from '@/components/PageToolbar'
import { SelectBox } from '@/components/Field'
import { Shell } from '@/components/Shell'
import { Badge } from '@/components/ui/badge'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { api } from '@/lib/api'

export function ProjectIssuesPage({ projectKey }: { projectKey: string }) {
  const navigate = useNavigate()
  const [status, setStatus] = useState('all')
  const [env, setEnv] = useState('all')
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectKey],
    queryFn: () => api.issues(status, env, projectKey),
  })
  const project = projects.data?.find((p) => p.key === projectKey)

  return (
    <Shell>
      <PageToolbar
        title={
          <h1 className="flex flex-wrap items-baseline gap-2 text-xl font-semibold tracking-tight">
            <span className="font-mono">{projectKey}</span>
            {project ? <span className="font-normal text-muted-foreground">{project.name}</span> : null}
          </h1>
        }
        description={
          project ? (
            <div className="mt-1.5 flex flex-wrap gap-1.5">
              <Badge kind="Team">{project.team_name}</Badge>
              {project.is_default ? <Badge kind="Default">yes</Badge> : null}
            </div>
          ) : undefined
        }
        onRefresh={() => issues.refetch()}
        refreshing={issues.isFetching}
        actions={
          <DropdownMenuItem
            onSelect={() => navigate({ to: '/projects/$key/detail', params: { key: projectKey } })}
          >
            <FolderKanban />
            View project
          </DropdownMenuItem>
        }
        filters={
          <div className="flex gap-2">
            <SelectBox
              aria-label="Status"
              className="w-36"
              value={status}
              onValueChange={setStatus}
              options={[
                { value: 'all', label: 'All statuses' },
                { value: 'open', label: 'Open' },
                { value: 'muted', label: 'Muted' },
                { value: 'resolved', label: 'Resolved' },
              ]}
            />
            <SelectBox
              aria-label="Environment"
              className="w-44"
              value={env}
              onValueChange={setEnv}
              options={[
                { value: 'all', label: 'All environments' },
                { value: '', label: 'Production' },
              ]}
            />
          </div>
        }
      />
      {projects.data && !project ? (
        <p className="text-sm text-destructive">Project not found.</p>
      ) : (
        <IssueList
          key={`${status}-${env}-${projectKey}`}
          issues={issues.data}
          loading={issues.isLoading}
          empty="No issues on this project."
          hideProject
        />
      )}
    </Shell>
  )
}
