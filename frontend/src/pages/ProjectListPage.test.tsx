import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ProjectListPage } from './ProjectListPage'

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    projects: vi.fn(),
    createProject: vi.fn(),
    teams: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const project = {
  id: 'p1',
  name: 'App',
  slug: 'app',
  key: 'APP',
  team_id: 't1',
  team_name: 'Engineering',
  is_default: true,
  archived: false,
  open_count: 0,
  slack_quiet_environments: [],
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('ProjectListPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      user: {
        id: 'u1',
        organisation_id: 'o1',
        email: 'admin@bugdocket',
        name: 'Owner',
        role: 'owner',
        has_avatar: false,
        issue_preview: true,
      },
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    })
    vi.mocked(api.projects).mockResolvedValue([project])
  })

  it('lists projects', async () => {
    render(wrap(<ProjectListPage />))
    expect(await screen.findByText('App')).toBeInTheDocument()
  })

  it('shows a fetch error instead of an empty list', async () => {
    vi.mocked(api.projects).mockRejectedValue(new Error('internal error'))
    render(wrap(<ProjectListPage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
    expect(screen.queryByText('No projects yet.')).not.toBeInTheDocument()
  })
})
