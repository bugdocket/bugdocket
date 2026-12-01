import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { IngestKeyDetailPage } from './IngestKeyDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    ingestKeys: vi.fn(),
    ingestKey: vi.fn(),
    archiveIngestKey: vi.fn(),
    updateIngestKeyReach: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('IngestKeyDetailPage', () => {
  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.ingestKeys).mockResolvedValue([
      {
        id: 'k1',
        name: 'VPC',
        dsn_id: 2,
        public_key: 'pub',
        reach: 'internal',
        internal_dsn: 'http://pub:sec@ingest.internal/2',
      },
    ])
    vi.mocked(api.ingestKey).mockResolvedValue({
      id: 'k1',
      name: 'VPC',
      dsn_id: 2,
      public_key: 'pub',
      reach: 'internal',
      internal_dsn: 'http://pub:sec@ingest.internal/2',
    })
  })

  it('shows only the internal DSN for an internal key', async () => {
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('http://pub:sec@ingest.internal/2')).toBeInTheDocument()
    expect(screen.getByText(/sentry_sdk.init\(dsn="http:\/\/pub:sec@ingest.internal\/2"\)/)).toBeInTheDocument()
    expect(screen.queryByText(/127\.0\.0\.1/)).not.toBeInTheDocument()
    expect(screen.queryByText('Public DSN')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/ingest' })
  })
})
