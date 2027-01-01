import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TokensPage } from './TokensPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    tokens: vi.fn(),
    createToken: vi.fn(),
    revokeToken: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('TokensPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.tokens).mockResolvedValue([])
    vi.mocked(api.createToken).mockResolvedValue({
      id: 'tok1',
      name: 'MCP',
      token_prefix: 'bdkt_ab',
      token: 'bdkt_secret',
      created_at: '2026-01-01T00:00:00Z',
    })
  })

  it('shows the empty state', async () => {
    render(wrap(<TokensPage />))
    expect(await screen.findByText('No API tokens yet.')).toBeInTheDocument()
  })

  it('shows a list fetch error', async () => {
    vi.mocked(api.tokens).mockRejectedValue(new Error('internal error'))
    render(wrap(<TokensPage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })

  it('creates a token and shows the secret once', async () => {
    render(wrap(<TokensPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Create token' }))
    fireEvent.change(await screen.findByPlaceholderText('MCP'), { target: { value: 'MCP' } })
    const password = document.querySelector('input[type="password"]')
    if (!(password instanceof HTMLInputElement)) throw new Error('missing password')
    fireEvent.change(password, { target: { value: 'password12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Create' }))
    await waitFor(() => expect(api.createToken).toHaveBeenCalled())
    expect(await screen.findByText('bdkt_secret')).toBeInTheDocument()
  })
})
