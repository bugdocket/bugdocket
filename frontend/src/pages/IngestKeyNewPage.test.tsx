import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IngestKeyNewPage } from './IngestKeyNewPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: { createIngestKey: vi.fn() },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('IngestKeyNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.createIngestKey).mockResolvedValue({
      id: 'k2',
      name: 'Browser',
      dsn_id: 2,
      public_key: 'pub',
      reach: 'external',
    })
  })

  it('creates a key', async () => {
    render(wrap(<IngestKeyNewPage />))
    fireEvent.change(screen.getByPlaceholderText('Browser'), { target: { value: 'Browser' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    await waitFor(() => expect(api.createIngestKey).toHaveBeenCalledWith('Browser', 'external'))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/ingest/$id', params: { id: 'k2' } })
  })

  it('shows a create error', async () => {
    vi.mocked(api.createIngestKey).mockRejectedValue(new Error('name is required'))
    render(wrap(<IngestKeyNewPage />))
    fireEvent.change(screen.getByPlaceholderText('Browser'), { target: { value: 'Browser' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(await screen.findByText('name is required')).toBeInTheDocument()
  })
})
