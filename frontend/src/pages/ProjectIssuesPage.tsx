import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { FolderKanban } from 'lucide-react'
import { useEffect, useState } from 'react'
import { DEFAULT_ORDER, DEFAULT_PAGE_SIZE, DEFAULT_SORT, IssueList } from '@/components/IssueList'
import { IssueSearchField } from '@/components/IssueSearchField'
import { MultiSelect } from '@/components/MultiSelect'
import { PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { Badge } from '@/components/ui/badge'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { PersonLabel } from '@/components/UserAvatar'
import { api } from '@/lib/api'

export function ProjectIssuesPage({ projectKey }: { projectKey: string }) {
  const navigate = useNavigate()
  const [status, setStatus] = useState<string[]>([])
  const [env, setEnv] = useState<string[]>([])
  const [assigneeFilter, setAssigneeFilter] = useState<string[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)
  const [search, setSearch] = useState('')
  const [q, setQ] = useState('')
  const [sort, setSort] = useState(DEFAULT_SORT)
  const [order, setOrder] = useState(DEFAULT_ORDER)
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const people = useQuery({ queryKey: ['users'], queryFn: api.users })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectKey, assigneeFilter, page, pageSize, q, sort, order],
    queryFn: () =>
      api.issues(
        status.length ? status : ['all'],
        env.length ? env : ['all'],
        projectKey,
        assigneeFilter,
        page,
        pageSize,
        q,
        sort,
        order,
      ),
    placeholderData: keepPreviousData,
  })
  useEffect(() => {
    const t = window.setTimeout(() => setQ(search.trim()), 300)
    return () => window.clearTimeout(t)
  }, [search])
  useEffect(() => {
    setPage(1)
  }, [status, env, projectKey, assigneeFilter, q, sort, order])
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
            <IssueSearchField
              value={search}
              onChange={(value) => {
                setSearch(value)
                if (!value.trim()) setQ('')
              }}
            />
            <MultiSelect
              aria-label="Status"
              className="w-44"
              placeholder="All statuses"
              value={status}
              onChange={setStatus}
              options={[
                { value: 'open', label: 'Open' },
                { value: 'muted', label: 'Muted' },
                { value: 'resolved', label: 'Resolved' },
                { value: 'archived', label: 'Archived' },
              ]}
            />
            <MultiSelect
              aria-label="Environment"
              className="w-44"
              placeholder="All environments"
              value={env}
              onChange={setEnv}
              options={[{ value: 'production', label: 'Production' }]}
            />
            <MultiSelect
              aria-label="Assignee"
              className="w-44"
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
          </div>
        }
      />
      {projects.data && !project ? (
        <p className="text-sm text-destructive">Project not found.</p>
      ) : (
        <IssueList
          key={`${status.join(',')}-${env.join(',')}-${projectKey}-${assigneeFilter.join(',')}-${q}-${sort}-${order}`}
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
          empty={q ? 'No issues match these filters.' : 'No issues on this project.'}
          hideProject
        />
      )}
    </Shell>
  )
}
