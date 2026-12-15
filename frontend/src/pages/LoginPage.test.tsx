import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    login: vi.fn(),
  },
}))

import { api } from '@/lib/api'

describe('LoginPage', () => {
  it('shows the release version under the sign-in card', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      user: null,
      version: 'v0.2.0',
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
