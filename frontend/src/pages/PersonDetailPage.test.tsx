import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PersonDetailPage } from './PersonDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    user: vi.fn(),
    teams: vi.fn(),
    updateUser: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const user = {
  id: 'u1',
  name: 'Jane Doe',
  email: 'jane@example.com',
  role: 'member' as const,
  disabled: false,
  has_avatar: false,
  team_ids: ['t1'],
  team_names: ['Engineering'],
  created_at: '2026-01-01T00:00:00Z',
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('PersonDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.user).mockResolvedValue(user)
    vi.mocked(api.teams).mockResolvedValue([
      {
        id: 't1',
        name: 'Engineering',
        slug: 'engineering',
        linear_team_id: null,
        linear_team_name: null,
        archived: false,
        member_count: 1,
        project_count: 1,
      },
    ])
    vi.mocked(api.updateUser).mockResolvedValue(user)
  })

  it('returns to the people list after a successful save', async () => {
    render(wrap(<PersonDetailPage id="u1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/people' }))
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateUser).mockRejectedValue(new Error('at least one owner is required'))
    render(wrap(<PersonDetailPage id="u1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('at least one owner is required')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })
})
