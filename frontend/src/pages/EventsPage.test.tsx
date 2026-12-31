import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import type { EventListItem } from '@/lib/api'
import { EventsPage } from './EventsPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
}))

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
    events: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function row(): EventListItem {
  return {
    event_id: 'abc',
    timestamp: '2026-11-25T15:38:29Z',
    level: 'error',
    environment: 'production',
    release: '1.0.0',
    platform: 'python',
    issue_public_id: 'APP-1',
    issue_title: 'ValueError: user 42 failed',
    issue_status: 'open',
    project_key: 'APP',
    project_name: 'App',
    team_name: 'Engineering',
  }
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <EventsPage />
      </TooltipProvider>
    </QueryClientProvider>,
  )
}

describe('EventsPage', () => {
  afterEach(() => cleanup())
  beforeEach(() => {
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.events).mockResolvedValue({ items: [], total: 0, page: 1, page_size: 25, environments: [] })
  })

  it('shows the empty state and asks for every event', async () => {
    renderPage()
    expect(await screen.findByText('No events yet.')).toBeInTheDocument()
    expect(api.events).toHaveBeenCalledWith(['all'], [], ['all'], 1, 25, '', 'timestamp', 'desc')
  })

  it('renders an event row', async () => {
    vi.mocked(api.events).mockResolvedValue({ items: [row()], total: 1, page: 1, page_size: 25, environments: ['production'] })
    renderPage()
    expect(await screen.findByText('ValueError: user 42 failed')).toBeInTheDocument()
    expect(screen.getByText('APP-1')).toBeInTheDocument()
    expect(screen.getByText('Engineering')).toBeInTheDocument()
    expect(screen.getByText('APP')).toBeInTheDocument()
    expect(screen.getByText('python')).toBeInTheDocument()
  })

  it('offers every environment that has events', async () => {
    vi.mocked(api.events).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 25,
      environments: ['production', 'staging', 'prod'],
    })
    renderPage()
    const user = userEvent.setup()
    await user.click(await screen.findByRole('button', { name: 'Environment' }))
    expect(await screen.findByRole('menuitemcheckbox', { name: 'Staging' })).toBeInTheDocument()
    expect(screen.getAllByRole('menuitemcheckbox', { name: 'Production' })).toHaveLength(1)
  })

  it('shows a fetch failure instead of an empty list', async () => {
    vi.mocked(api.events).mockRejectedValue(new Error('internal error'))
    renderPage()
    expect(await screen.findByText('internal error')).toBeInTheDocument()
    expect(screen.queryByText('No events yet.')).not.toBeInTheDocument()
  })
})
