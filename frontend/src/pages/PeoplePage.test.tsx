import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PeoplePage } from './PeoplePage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    users: vi.fn(),
    invites: vi.fn(),
    updateUser: vi.fn(),
    revokeInvite: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const person = {
  id: 'u2',
  name: 'Jane Doe',
  email: 'jane@example.com',
  role: 'member' as const,
  disabled: false,
  has_avatar: false,
  team_ids: ['t1'],
  team_names: ['Engineering'],
  created_at: '2026-01-01T00:00:00Z',
}

const invite = {
  id: 'inv1',
  email: 'sam@example.com',
  role: 'member' as const,
  team_ids: ['t1'],
  expires_at: '2099-01-01T00:00:00Z',
  created_at: '2026-01-01T00:00:00Z',
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('PeoplePage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.users).mockResolvedValue([person])
    vi.mocked(api.invites).mockResolvedValue([invite])
    vi.mocked(api.updateUser).mockResolvedValue(person)
    vi.mocked(api.revokeInvite).mockResolvedValue({ ok: true })
  })

  it('lists people and pending invites', async () => {
    render(wrap(<PeoplePage />))
    expect(await screen.findByText('Jane Doe')).toBeInTheDocument()
    expect(screen.getByText(/jane@example.com/)).toBeInTheDocument()
    expect(screen.getByText('sam@example.com')).toBeInTheDocument()
  })

  it('shows a list fetch error', async () => {
    vi.mocked(api.users).mockRejectedValue(new Error('internal error'))
    render(wrap(<PeoplePage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })

  it('shows disable and revoke failures', async () => {
    const user = userEvent.setup()
    vi.mocked(api.updateUser).mockRejectedValue(new Error('owners only'))
    vi.mocked(api.revokeInvite).mockRejectedValue(new Error(''))
    render(wrap(<PeoplePage />))
    await user.click(await screen.findByRole('button', { name: 'jane@example.com actions' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Disable' }))
    expect(await screen.findByText('owners only')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'sam@example.com invite actions' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Revoke' }))
    expect(await screen.findByText('Could not revoke this invite. Try again.')).toBeInTheDocument()
  })

  it('refreshes after a successful disable', async () => {
    const user = userEvent.setup()
    render(wrap(<PeoplePage />))
    await user.click(await screen.findByRole('button', { name: 'jane@example.com actions' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Disable' }))
    await waitFor(() => expect(api.updateUser).toHaveBeenCalledWith('u2', { disabled: true }))
  })
})
