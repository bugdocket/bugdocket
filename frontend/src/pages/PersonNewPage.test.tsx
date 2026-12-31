import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PersonNewPage } from './PersonNewPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    teams: vi.fn(),
    createInvite: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('PersonNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.teams).mockResolvedValue([
      { id: 't1', name: 'Engineering', slug: 'engineering', archived: false, member_count: 1, project_count: 1 },
    ])
    vi.mocked(api.createInvite).mockResolvedValue({
      id: 'inv1',
      email: 'dev@example.com',
      role: 'member',
      team_ids: [],
      token: 'tok-secret',
      expires_at: '2099-01-01T00:00:00Z',
      created_at: '2026-01-01T00:00:00Z',
    })
  })

  it('shows a New breadcrumb and the invite URL after create', async () => {
    const user = userEvent.setup()
    render(wrap(<PersonNewPage />))
    expect(await screen.findByRole('link', { name: 'People' })).toHaveAttribute('href', '/settings/people')
    expect(screen.getByText('New', { selector: '[aria-current="page"]' })).toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'dev@example.com' } })
    await user.click(screen.getByRole('button', { name: 'Select' }))
    await user.click(await screen.findByRole('menuitemcheckbox', { name: 'Engineering' }))
    await user.keyboard('{Escape}')
    fireEvent.click(screen.getByRole('button', { name: 'Create invite link' }))
    expect(await screen.findByText(/\/invite\/tok-secret/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Invite created' })).toBeInTheDocument()
    expect(screen.getByText('Invite created', { selector: '[aria-current="page"]' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'People' })).toBeNull()
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    fireEvent.click(screen.getByRole('button', { name: 'Done' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/people' }))
  })

  it('asks for a team before inviting a member', async () => {
    render(wrap(<PersonNewPage />))
    fireEvent.change(await screen.findByRole('textbox'), { target: { value: 'dev@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Create invite link' }))
    expect(await screen.findByText('Choose at least one team for this member.')).toBeInTheDocument()
    expect(api.createInvite).not.toHaveBeenCalled()
  })
})
