import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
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
})
