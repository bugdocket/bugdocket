import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { FolderKanban } from 'lucide-react'
import { useEffect, useState } from 'react'
import { DEFAULT_PAGE_SIZE, IssueList } from '@/components/IssueList'
import { MultiSelect } from '@/components/MultiSelect'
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
  const [assigneeFilter, setAssigneeFilter] = useState<string[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const people = useQuery({ queryKey: ['people'], queryFn: api.people })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectKey, assigneeFilter, page, pageSize],
    queryFn: () => api.issues(status, env, projectKey, assigneeFilter, page, pageSize),
  })
  useEffect(() => {
    setPage(1)
  }, [status, env, projectKey, assigneeFilter])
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
          <div className="flex flex-wrap gap-2">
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
            <MultiSelect
              aria-label="Assignee"
              className="w-52"
              placeholder="All people"
              value={assigneeFilter}
              onChange={setAssigneeFilter}
              options={[
                { value: 'unassigned', label: 'Unassigned' },
                ...(people.data ?? []).map((p) => ({
                  value: p.id,
                  label: p.name.trim() || p.email,
                })),
              ]}
            />
          </div>
        }
      />
      {projects.data && !project ? (
        <p className="text-sm text-destructive">Project not found.</p>
      ) : (
        <IssueList
          key={`${status}-${env}-${projectKey}-${assigneeFilter.join(',')}`}
          issues={issues.data?.items}
          total={issues.data?.total}
          page={issues.data?.page ?? page}
          pageSize={issues.data?.page_size ?? pageSize}
          onPageChange={setPage}
          onPageSizeChange={(size) => {
            setPageSize(size)
            setPage(1)
          }}
          loading={issues.isLoading}
          empty="No issues on this project."
          hideProject
        />
      )}
    </Shell>
  )
}
