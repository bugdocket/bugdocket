import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import type { EventDetail } from '@/lib/api'
import { EventPage } from './EventPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({
    children,
    to,
    params,
  }: {
    children?: ReactNode
    to?: string
    params?: { id?: string }
  }) => <a href={params?.id ? `/issues/${params.id}` : String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    event: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const event: EventDetail = {
  event_id: 'abc',
  timestamp: '2026-11-25T15:38:29Z',
  tags: {},
  exceptions: [],
  message: 'boom',
  payload: { event_id: 'abc' },
  level: 'error',
  environment: 'production',
  issue_public_id: 'APP-1',
  issue_title: 'ValueError: boom',
  issue_status: 'open',
  project_name: 'App',
  team_name: 'Engineering',
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <EventPage eventId="abc" />
      </TooltipProvider>
    </QueryClientProvider>,
  )
}

describe('EventPage', () => {
  afterEach(() => cleanup())
  beforeEach(() => {
    vi.mocked(api.event).mockResolvedValue(event)
  })

  it('links to the issue and skips the activity chart', async () => {
    renderPage()
    const issue = await screen.findByRole('link', { name: 'APP-1' })
    expect(issue).toHaveAttribute('href', '/issues/APP-1')
    expect(screen.getByRole('link', { name: '← Events' })).toHaveAttribute('href', '/events')
    expect(screen.getByRole('heading', { name: 'ValueError: boom' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Activity' })).not.toBeInTheDocument()
    expect(screen.queryByText('No events in the last 28 days.')).not.toBeInTheDocument()
  })
})
