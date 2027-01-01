import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ProjectNotificationsPage } from './ProjectNotificationsPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
}))

vi.mock('@/lib/api', () => ({
  api: { projects: vi.fn() },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('ProjectNotificationsPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.projects).mockResolvedValue([
      {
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
        slack_channel_id: '#app-alerts',
      },
    ])
  })

  it('lists Slack for the project', async () => {
    render(wrap(<ProjectNotificationsPage projectKey="APP" />))
    expect(await screen.findByText('Slack')).toBeInTheDocument()
    expect(screen.getByText('#app-alerts')).toBeInTheDocument()
  })

  it('shows a fetch error', async () => {
    vi.mocked(api.projects).mockRejectedValue(new Error('internal error'))
    render(wrap(<ProjectNotificationsPage projectKey="APP" />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })
})
