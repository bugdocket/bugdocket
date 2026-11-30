import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IngestKeyDetailPage } from './IngestKeyDetailPage'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => vi.fn(),
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    ingestKeys: vi.fn(),
    ingestKey: vi.fn(),
    archiveIngestKey: vi.fn(),
    updateIngestKeyReach: vi.fn(),
  },
}))

import { api, type IngestKey } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

const internalKey: IngestKey = {
  id: 'k1',
  name: 'VPC',
  dsn_id: 2,
  public_key: 'pub',
  reach: 'internal',
  internal_dsn: 'http://pub:sec@ingest.internal/2',
}

function mockKey(key: IngestKey) {
  vi.mocked(api.ingestKeys).mockResolvedValue([key])
  vi.mocked(api.ingestKey).mockResolvedValue(key)
}

describe('IngestKeyDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    mockKey(internalKey)
  })

  it('shows only the internal DSN for an internal key', async () => {
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('http://pub:sec@ingest.internal/2')).toBeInTheDocument()
    expect(screen.getByText(/sentry_sdk.init\(dsn="http:\/\/pub:sec@ingest.internal\/2"\)/)).toBeInTheDocument()
    expect(screen.queryByText(/127\.0\.0\.1/)).not.toBeInTheDocument()
    expect(screen.queryByText('Public DSN')).not.toBeInTheDocument()
  })

  it('shows only the public DSN for an external key', async () => {
    mockKey({
      ...internalKey,
      name: 'Browser',
      reach: 'external',
      dsn: 'https://pub:sec@bugs.example.com/2',
      internal_dsn: undefined,
    })
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('https://pub:sec@bugs.example.com/2')).toBeInTheDocument()
    expect(screen.queryByText(/ingest\.internal/)).not.toBeInTheDocument()
    expect(screen.queryByText('Set INGEST_URL on the server to copy the internal DSN.')).not.toBeInTheDocument()
  })

  it('shows both DSNs when the key accepts either listener', async () => {
    mockKey({
      ...internalKey,
      reach: 'both',
      dsn: 'https://pub:sec@bugs.example.com/2',
      internal_dsn: 'http://pub:sec@ingest.internal/2',
    })
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('Public DSN')).toBeInTheDocument()
    expect(screen.getByText('Internal DSN')).toBeInTheDocument()
    expect(screen.getByText('https://pub:sec@bugs.example.com/2')).toBeInTheDocument()
    expect(screen.getByText('http://pub:sec@ingest.internal/2')).toBeInTheDocument()
  })

  it('explains a missing internal DSN instead of offering the public one', async () => {
    mockKey({ ...internalKey, internal_dsn: undefined })
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('Set INGEST_URL on the server to copy the internal DSN.')).toBeInTheDocument()
    expect(screen.queryByText(/bugs\.example\.com/)).not.toBeInTheDocument()
  })
})
