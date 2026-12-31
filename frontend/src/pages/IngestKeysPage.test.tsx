import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IngestKeysPage } from './IngestKeysPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    ingestKeys: vi.fn(),
    archiveIngestKey: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('IngestKeysPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.ingestKeys).mockResolvedValue([
      { id: 'k1', name: 'Default', dsn_id: 1, public_key: 'pub', reach: 'external', dsn: 'http://pub:sec@127.0.0.1/1' },
    ])
  })

  it('lists keys', async () => {
    render(wrap(<IngestKeysPage />))
    expect(await screen.findByText('Default')).toBeInTheDocument()
  })

  it('shows the empty state', async () => {
    vi.mocked(api.ingestKeys).mockResolvedValue([])
    render(wrap(<IngestKeysPage />))
    expect(await screen.findByText('No ingest keys.')).toBeInTheDocument()
  })

  it('shows a fetch error', async () => {
    vi.mocked(api.ingestKeys).mockRejectedValue(new Error('internal error'))
    render(wrap(<IngestKeysPage />))
    expect(await screen.findByText('internal error')).toBeInTheDocument()
  })
})
