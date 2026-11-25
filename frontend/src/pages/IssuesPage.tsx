import { useQuery } from '@tanstack/react-query'
import { FunnelX } from 'lucide-react'
import { useState } from 'react'
import { IssueList } from '@/components/IssueList'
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
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const issues = useQuery({
    queryKey: ['issues', status, env, projectsFilter],
    queryFn: () => api.issues(status, env, projectsFilter),
  })
  const oneProject = projectsFilter.length === 1 && projectsFilter[0] !== 'unassigned'
  const hasFilters = status !== 'all' || env !== 'all' || projectsFilter.length > 0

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
            {hasFilters ? (
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setStatus('all')
                  setEnv('all')
                  setProjectsFilter([])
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
        key={`${status}-${env}-${projectsFilter.join(',')}`}
        issues={issues.data}
        loading={issues.isLoading}
        empty={
          projectsFilter.length > 0 || env === 'all' || status !== 'open'
            ? 'No issues match these filters.'
            : 'No issues yet. Paste the org DSN into a Sentry SDK and throw.'
        }
        hideProject={oneProject}
      />
    </Shell>
  )
}
