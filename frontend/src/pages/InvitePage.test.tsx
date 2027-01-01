import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { InvitePage } from './InvitePage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    invitePreview: vi.fn(),
    acceptInvite: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('InvitePage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.invitePreview).mockResolvedValue({
      email: 'jane@example.com',
      role: 'member',
      org_name: 'Acme',
      expires_at: '2099-01-01T00:00:00Z',
      accepted: false,
    })
    vi.mocked(api.acceptInvite).mockResolvedValue({
      user: {
        id: 'u2',
        organisation_id: 'o1',
        email: 'jane@example.com',
        name: '',
        role: 'member',
        has_avatar: false,
        issue_preview: true,
      },
    })
  })

  it('shows a preview error', async () => {
    vi.mocked(api.invitePreview).mockRejectedValue(new Error('invite is no longer valid'))
    render(wrap(<InvitePage token="tok" />))
    expect(await screen.findByText('invite is no longer valid')).toBeInTheDocument()
  })

  it('rejects a short password and a password longer than 72 characters', async () => {
    render(wrap(<InvitePage token="tok" />))
    await screen.findByText('Choose a password')
    const input = document.querySelector('input[type="password"]')
    if (!(input instanceof HTMLInputElement)) throw new Error('missing password')
    fireEvent.change(input, { target: { value: 'short' } })
    fireEvent.click(screen.getByRole('button', { name: 'Accept invite' }))
    expect(await screen.findByText('Password must be at least 10 characters.')).toBeInTheDocument()
    expect(api.acceptInvite).not.toHaveBeenCalled()

    fireEvent.change(input, { target: { value: 'a'.repeat(73) } })
    fireEvent.click(screen.getByRole('button', { name: 'Accept invite' }))
    expect(await screen.findByText('Password must be at most 72 characters.')).toBeInTheDocument()
    expect(api.acceptInvite).not.toHaveBeenCalled()
  })

  it('shows an accept failure', async () => {
    vi.mocked(api.acceptInvite).mockRejectedValue(new Error('invite is no longer valid'))
    render(wrap(<InvitePage token="tok" />))
    await screen.findByText('Choose a password')
    const failInput = document.querySelector('input[type="password"]')
    if (!(failInput instanceof HTMLInputElement)) throw new Error('missing password')
    fireEvent.change(failInput, { target: { value: 'password12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Accept invite' }))
    expect(await screen.findByText('invite is no longer valid')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('accepts a valid invite', async () => {
    render(wrap(<InvitePage token="tok" />))
    await screen.findByText('Choose a password')
    const okInput = document.querySelector('input[type="password"]')
    if (!(okInput instanceof HTMLInputElement)) throw new Error('missing password')
    fireEvent.change(okInput, { target: { value: 'password12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Accept invite' }))
    await waitFor(() => expect(api.acceptInvite).toHaveBeenCalledWith('tok', 'password12'))
    expect(navigate).toHaveBeenCalledWith({ to: '/issues' })
  })
})
