import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn().mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      user: null,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
    }),
    login: vi.fn(),
  },
}))

import { api } from '@/lib/api'

describe('LoginPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
  })

  it('marks the sign-in box with the corner fold', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const { container } = render(
      <QueryClientProvider client={client}>
        <LoginPage />
      </QueryClientProvider>,
    )
    expect(await screen.findByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    expect(container.getElementsByClassName('corner-mark')).toHaveLength(1)
  })

  it('shows the release version under the sign-in card', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      user: null,
      version: 'v0.2.0',
      linear_poll_interval_ms: 30_000,
    })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <LoginPage />
      </QueryClientProvider>,
    )
    expect(await screen.findByText('v0.2.0')).toBeInTheDocument()
    const heading = screen.getByRole('heading', { name: 'bugdocket' })
    expect(heading.compareDocumentPosition(screen.getByText('v0.2.0')) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('shows a bootstrap failure and still lets the person sign in', async () => {
    vi.mocked(api.bootstrap).mockRejectedValue(new Error(''))
    vi.mocked(api.login).mockResolvedValue({
      user: {
        id: 'u1',
        organisation_id: 'o1',
        email: 'admin@bugdocket',
        name: 'Owner',
        role: 'owner',
        has_avatar: false,
        issue_preview: true,
      },
    })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const { container } = render(
      <QueryClientProvider client={client}>
        <LoginPage />
      </QueryClientProvider>,
    )
    expect(await screen.findByText('Could not load sign-in details. You can still sign in.')).toBeInTheDocument()
    const email = container.querySelector('input[type="email"]')
    const password = container.querySelector('input[type="password"]')
    if (!(email instanceof HTMLInputElement) || !(password instanceof HTMLInputElement)) throw new Error('missing fields')
    fireEvent.change(email, { target: { value: 'admin@bugdocket' } })
    fireEvent.change(password, { target: { value: 'password12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    await waitFor(() => expect(api.login).toHaveBeenCalled())
  })

  it('shows invalid credentials', async () => {
    vi.mocked(api.login).mockRejectedValue(new Error('invalid credentials'))
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const { container } = render(
      <QueryClientProvider client={client}>
        <LoginPage />
      </QueryClientProvider>,
    )
    await screen.findByRole('button', { name: 'Sign in' })
    const email = container.querySelector('input[type="email"]')
    const password = container.querySelector('input[type="password"]')
    if (!(email instanceof HTMLInputElement) || !(password instanceof HTMLInputElement)) throw new Error('missing fields')
    fireEvent.change(email, { target: { value: 'admin@bugdocket' } })
    fireEvent.change(password, { target: { value: 'wrong-password' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('invalid credentials')).toBeInTheDocument()
  })

  it('sends a signed-in member to Issues even while the owner is still in the wizard', async () => {
    vi.mocked(api.login).mockResolvedValue({
      user: {
        id: 'u2',
        organisation_id: 'o1',
        email: 'jane@example.com',
        name: 'Jane Doe',
        role: 'member',
        has_avatar: false,
        issue_preview: true,
      },
    })
    vi.mocked(api.bootstrap)
      .mockResolvedValueOnce({
        needs_setup: false,
        needs_onboarding: false,
        user: null,
        version: 'dev',
        linear_poll_interval_ms: 30_000,
      })
      .mockResolvedValue({
        needs_setup: false,
        needs_onboarding: false,
        user: {
          id: 'u2',
          organisation_id: 'o1',
          email: 'jane@example.com',
          name: 'Jane Doe',
          role: 'member',
          has_avatar: false,
          issue_preview: true,
        },
        version: 'dev',
        linear_poll_interval_ms: 30_000,
      })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const { container } = render(
      <QueryClientProvider client={client}>
        <LoginPage />
      </QueryClientProvider>,
    )
    await screen.findByRole('button', { name: 'Sign in' })
    const email = container.querySelector('input[type="email"]')
    const password = container.querySelector('input[type="password"]')
    if (!(email instanceof HTMLInputElement) || !(password instanceof HTMLInputElement)) throw new Error('missing fields')
    fireEvent.change(email, { target: { value: 'jane@example.com' } })
    fireEvent.change(password, { target: { value: 'password12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/issues' }))
  })
})
