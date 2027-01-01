import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Project } from '@/lib/api'
import { ProjectIssuesPage } from './ProjectIssuesPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
}))

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/components/IssueList', () => ({
  IssueList: ({ error }: { error?: Error | null }) => <div>{error ? error.message : 'list'}</div>,
  DEFAULT_PAGE_SIZE: 25,
  DEFAULT_SORT: 'last_seen',
  DEFAULT_ORDER: 'desc',
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
    issues: vi.fn(),
    users: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function project(partial: Partial<Project> & Pick<Project, 'key' | 'name' | 'team_name'>): Project {
  return {
    id: '1',
    slug: partial.key.toLowerCase(),
    team_id: 't1',
    is_default: false,
    archived: false,
    open_count: 0,
    slack_quiet_environments: [],
    ...partial,
  }
}

function renderPage(key: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <ProjectIssuesPage projectKey={key} />
    </QueryClientProvider>,
  )
}

describe('ProjectIssuesPage badges', () => {
  beforeEach(() => {
    vi.mocked(api.issues).mockResolvedValue({ items: [], total: 0, page: 1, page_size: 25 })
    vi.mocked(api.users).mockResolvedValue([])
  })

  it('labels the team and default-project badges', async () => {
    vi.mocked(api.projects).mockResolvedValue([
      project({ key: 'PRD', name: 'Production', team_name: 'Ops', is_default: true }),
    ])
    renderPage('PRD')
    expect(await screen.findByText('Team:')).toBeInTheDocument()
    expect(screen.getByText('Ops')).toBeInTheDocument()
    expect(screen.getByText('Default:')).toBeInTheDocument()
    expect(screen.getByText('yes')).toBeInTheDocument()
  })

  it('shows a fetch failure instead of an empty list', async () => {
    vi.mocked(api.projects).mockResolvedValue([
      project({ key: 'PRD', name: 'Production', team_name: 'Ops', is_default: true }),
    ])
    vi.mocked(api.issues).mockRejectedValue(new Error('internal error'))
    renderPage('PRD')
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })
})
