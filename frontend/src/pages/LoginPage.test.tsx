import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn().mockResolvedValue({ needs_setup: false }),
    login: vi.fn(),
  },
}))

describe('LoginPage', () => {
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
})
