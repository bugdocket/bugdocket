import { useQuery } from '@tanstack/react-query'
import { FunnelX } from 'lucide-react'
import { useEffect, useState } from 'react'
import { DEFAULT_PAGE_SIZE, IssueList } from '@/components/IssueList'
import { MultiSelect } from '@/components/MultiSelect'
import { PageToolbar } from '@/components/PageToolbar'
import { SelectBox } from '@/components/Field'
import { Shell } from '@/components/Shell'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'

export function IssuesPage() {
  const [status, setStatus] = useState('open')
  const [env, setEnv] = useState('')
  const [projectsFilter, setProjectsFilter] = useState<string[]>([])
  const [assigneeFilter, setAssigneeFilter] = useState<string[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const people = useQuery({ queryKey: ['people'], queryFn: api.people })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectsFilter, assigneeFilter, page, pageSize],
    queryFn: () => api.issues(status, env, projectsFilter, assigneeFilter, page, pageSize),
  })
  useEffect(() => {
    setPage(1)
  }, [status, env, projectsFilter, assigneeFilter])
  const oneProject = projectsFilter.length === 1 && projectsFilter[0] !== 'unassigned'
  const hasFilters =
    status !== 'all' || env !== 'all' || projectsFilter.length > 0 || assigneeFilter.length > 0

  return (
    <Shell>
      <PageToolbar
        title="Issues"
        description="Production is loud. Other environments stay quiet unless you ask."
        onRefresh={() => issues.refetch()}
        refreshing={issues.isFetching}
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
                { value: '', label: 'Production' },
                { value: 'all', label: 'All environments' },
              ]}
            />
            <MultiSelect
              aria-label="Project"
              className="w-52"
              placeholder="All projects"
              value={projectsFilter}
              onChange={setProjectsFilter}
              options={[
                { value: 'unassigned', label: 'Unassigned' },
                ...(projects.data ?? []).map((p) => ({ value: p.key, label: `${p.key} · ${p.name}` })),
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
            {hasFilters ? (
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setStatus('all')
                  setEnv('all')
                  setProjectsFilter([])
                  setAssigneeFilter([])
                }}
              >
                <FunnelX />
                Clear all
              </Button>
            ) : null}
          </div>
        }
      />
      <IssueList
        key={`${status}-${env}-${projectsFilter.join(',')}-${assigneeFilter.join(',')}`}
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
        empty={
          projectsFilter.length > 0 || assigneeFilter.length > 0 || env === 'all' || status !== 'open'
            ? 'No issues match these filters.'
            : 'No issues yet. Paste the org DSN into a Sentry SDK and throw.'
        }
        hideProject={oneProject}
      />
    </Shell>
  )
}
