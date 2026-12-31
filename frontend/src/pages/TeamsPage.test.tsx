import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TeamsPage } from './TeamsPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    teams: vi.fn(),
    archiveTeam: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('TeamsPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.teams).mockResolvedValue([
      { id: 't1', name: 'Engineering', slug: 'engineering', archived: false, member_count: 1, project_count: 1 },
    ])
  })

  it('lists teams', async () => {
    render(wrap(<TeamsPage />))
    expect(await screen.findByText('Engineering')).toBeInTheDocument()
  })

  it('shows the empty state', async () => {
    vi.mocked(api.teams).mockResolvedValue([])
    render(wrap(<TeamsPage />))
    expect(await screen.findByText('No teams yet.')).toBeInTheDocument()
  })

  it('shows a fetch error', async () => {
    vi.mocked(api.teams).mockRejectedValue(new Error('internal error'))
    render(wrap(<TeamsPage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })
})
