import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { FunnelX } from 'lucide-react'
import { useEffect, useState } from 'react'
import { DEFAULT_ORDER, DEFAULT_PAGE_SIZE, DEFAULT_SORT, EventList } from '@/components/EventList'
import { IssueSearchField } from '@/components/IssueSearchField'
import { MultiSelect } from '@/components/MultiSelect'
import { PageToolbar } from '@/components/PageToolbar'
import { Shell } from '@/components/Shell'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'

const levelOptions = [
  { value: 'fatal', label: 'Fatal' },
  { value: 'error', label: 'Error' },
  { value: 'warning', label: 'Warning' },
  { value: 'info', label: 'Info' },
  { value: 'debug', label: 'Debug' },
]
const filterClass = 'w-44'

function orAll(values: string[]) {
  return values.length ? values : ['all']
}

function environmentLabel(name: string) {
  if (name !== name.toLowerCase()) return name
  return name.slice(0, 1).toUpperCase() + name.slice(1)
}

function environmentOptions(names: string[] | undefined) {
  let production = false
  const rest: { value: string; label: string }[] = []
  const seen = new Set<string>()
  for (const raw of names ?? []) {
    const name = raw.trim()
    if (!name || seen.has(name)) continue
    const lower = name.toLowerCase()
    if (lower === 'production' || lower === 'prod') {
      production = true
      continue
    }
    seen.add(name)
    rest.push({ value: name, label: environmentLabel(name) })
  }
  rest.sort((a, b) => a.label.localeCompare(b.label, undefined, { sensitivity: 'base' }))
  return production ? [{ value: 'production', label: 'Production' }, ...rest] : rest
}

export function EventsPage() {
  const [env, setEnv] = useState<string[]>([])
  const [projectsFilter, setProjectsFilter] = useState<string[]>([])
  const [level, setLevel] = useState<string[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE)
  const [search, setSearch] = useState('')
  const [q, setQ] = useState('')
  const [sort, setSort] = useState(DEFAULT_SORT)
  const [order, setOrder] = useState(DEFAULT_ORDER)
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const events = useQuery({
    queryKey: ['events', env, projectsFilter, level, page, pageSize, q, sort, order],
    queryFn: () => api.events(orAll(env), projectsFilter, orAll(level), page, pageSize, q, sort, order),
    placeholderData: keepPreviousData,
  })
  useEffect(() => {
    const t = window.setTimeout(() => setQ(search.trim()), 300)
    return () => window.clearTimeout(t)
  }, [search])
  useEffect(() => {
    setPage(1)
  }, [env, projectsFilter, level, q, sort, order])
  const hasFilters = env.length > 0 || projectsFilter.length > 0 || level.length > 0 || search.length > 0

  return (
    <Shell>
      <PageToolbar
        title="Events"
        onRefresh={() => events.refetch()}
        refreshing={events.isFetching}
        filters={
          <div className="flex flex-wrap gap-2">
            <IssueSearchField
              label="Search events"
              placeholder="Search ID, title, or event"
              value={search}
              onChange={(value) => {
                setSearch(value)
                if (!value.trim()) setQ('')
              }}
            />
            <MultiSelect
              aria-label="Environment"
              className={filterClass}
              placeholder="All environments"
              value={env}
              onChange={setEnv}
              options={environmentOptions(events.data?.environments)}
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
              aria-label="Level"
              className={filterClass}
              placeholder="All levels"
              value={level}
              onChange={setLevel}
              options={levelOptions}
            />
            {hasFilters ? (
              <Button
                type="button"
                variant="outline"
                className="h-8 rounded-lg"
                onClick={() => {
                  setEnv([])
                  setProjectsFilter([])
                  setLevel([])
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
      <EventList
        events={events.data?.items}
        total={events.data?.total}
        page={events.data?.page ?? page}
        pageSize={events.data?.page_size ?? pageSize}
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
        loading={events.isLoading}
        error={events.error}
        empty={hasFilters ? 'No events match these filters.' : 'No events yet.'}
      />
    </Shell>
  )
}
