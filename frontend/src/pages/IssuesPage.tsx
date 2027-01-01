import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { FunnelX } from 'lucide-react'
import { useEffect, useState } from 'react'
import { DEFAULT_ORDER, DEFAULT_PAGE_SIZE, DEFAULT_SORT, IssueList } from '@/components/IssueList'
import { IssueSearchField } from '@/components/IssueSearchField'
import { MultiSelect } from '@/components/MultiSelect'
import { PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { Button } from '@/components/ui/button'
import { PersonLabel } from '@/components/UserAvatar'
import { api } from '@/lib/api'

const statusOptions = [
  { value: 'open', label: 'Open' },
  { value: 'muted', label: 'Muted' },
  { value: 'resolved', label: 'Resolved' },
  { value: 'archived', label: 'Archived' },
]
const envOptions = [{ value: 'production', label: 'Production' }]
const filterClass = 'w-44'

function orAll(values: string[]) {
  return values.length ? values : ['all']
}

export function IssuesPage({
  project,
  assignee,
}: {
  project?: string
  assignee?: string
} = {}) {
  const [status, setStatus] = useState<string[]>(['open'])
  const [env, setEnv] = useState<string[]>(['production'])
  const [projectsFilter, setProjectsFilter] = useState<string[]>(project ? [project] : [])
  const [assigneeFilter, setAssigneeFilter] = useState<string[]>(assignee ? [assignee] : [])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)
  const [search, setSearch] = useState('')
  const [q, setQ] = useState('')
  const [sort, setSort] = useState(DEFAULT_SORT)
  const [order, setOrder] = useState(DEFAULT_ORDER)
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const people = useQuery({ queryKey: ['users'], queryFn: api.users })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectsFilter, assigneeFilter, page, pageSize, q, sort, order],
    queryFn: () =>
      api.issues(orAll(status), orAll(env), projectsFilter, assigneeFilter, page, pageSize, q, sort, order),
    placeholderData: keepPreviousData,
  })
  useEffect(() => {
    const t = window.setTimeout(() => setQ(search.trim()), 300)
    return () => window.clearTimeout(t)
  }, [search])
  useEffect(() => {
    setPage(1)
  }, [status, env, projectsFilter, assigneeFilter, q, sort, order])
  const oneProject = projectsFilter.length === 1 && projectsFilter[0] !== 'unassigned'
  const defaultFilters =
    status.length === 1 && status[0] === 'open' && env.length === 1 && env[0] === 'production'
  const hasFilters =
    status.length > 0 || env.length > 0 || projectsFilter.length > 0 || assigneeFilter.length > 0 || search.length > 0

  return (
    <Shell>
      <PageToolbar
        title="Issues"
        onRefresh={() => issues.refetch()}
        refreshing={issues.isFetching}
        filters={
          <div className="flex flex-wrap gap-2">
            <IssueSearchField
              value={search}
              onChange={(value) => {
                setSearch(value)
                if (!value.trim()) setQ('')
              }}
            />
            <MultiSelect
              aria-label="Status"
              className={filterClass}
              placeholder="All statuses"
              value={status}
              onChange={setStatus}
              options={statusOptions}
            />
            <MultiSelect
              aria-label="Environment"
              className={filterClass}
              placeholder="All environments"
              value={env}
              onChange={setEnv}
              options={envOptions}
            />
            <MultiSelect
              aria-label="Project"
              className={filterClass}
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
              className={filterClass}
              placeholder="All people"
              value={assigneeFilter}
              onChange={setAssigneeFilter}
              options={[
                { value: 'unassigned', label: 'Unassigned', content: <PersonLabel /> },
                ...(people.data ?? [])
                  .filter((p) => !('disabled' in p && p.disabled))
                  .map((p) => ({
                    value: p.id,
                    label: p.name.trim() || p.email,
                    content: (
                      <PersonLabel id={p.id} name={p.name} email={p.email} hasAvatar={p.has_avatar} />
                    ),
                  })),
              ]}
            />
            {hasFilters ? (
              <Button
                type="button"
                variant="outline"
                className="h-8 rounded-lg"
                onClick={() => {
                  setStatus([])
                  setEnv([])
                  setProjectsFilter([])
                  setAssigneeFilter([])
                  setSearch('')
                  setQ('')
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
        key={`${status.join(',')}-${env.join(',')}-${projectsFilter.join(',')}-${assigneeFilter.join(',')}-${q}-${sort}-${order}`}
        issues={issues.data?.items}
        total={issues.data?.total}
        page={issues.data?.page ?? page}
        pageSize={issues.data?.page_size ?? pageSize}
        sort={sort}
        order={order}
        onPageChange={setPage}
        onPageSizeChange={(size) => {
          setPageSize(size)
          setPage(1)
        }}
        onSortChange={(nextSort, nextOrder) => {
          setSort(nextSort)
          setOrder(nextOrder)
        }}
        loading={issues.isLoading}
        error={issues.error}
        empty={
          defaultFilters && projectsFilter.length === 0 && assigneeFilter.length === 0 && !q
            ? 'No issues yet. Paste the org DSN into a Sentry SDK and throw. The DSN is under Settings → Ingest keys.'
            : 'No issues match these filters.'
        }
        hideProject={oneProject}
      />
    </Shell>
  )
}
