import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { IngestKeyDetailPage } from './IngestKeyDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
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
    navigate.mockReset()
    mockKey(internalKey)
    HTMLElement.prototype.scrollIntoView = vi.fn()
  })

  it('shows only the internal DSN for an internal key', async () => {
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText('http://pub:sec@ingest.internal/2')).toBeInTheDocument()
    expect(screen.getByText(/sentry_sdk.init\(dsn="http:\/\/pub:sec@ingest.internal\/2"\)/)).toBeInTheDocument()
    expect(screen.queryByText(/127\.0\.0\.1/)).not.toBeInTheDocument()
    expect(screen.queryByText('Public DSN')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/ingest' })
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

  it('asks before saving a reach change and does not save when cancelled', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false)
    mockKey({
      ...internalKey,
      name: 'Browser',
      reach: 'external',
      dsn: 'https://pub:sec@bugs.example.com/2',
      internal_dsn: undefined,
    })
    const user = userEvent.setup()
    render(wrap(<IngestKeyDetailPage id="k1" />))
    await screen.findByText('https://pub:sec@bugs.example.com/2')
    await user.click(screen.getByRole('combobox', { name: 'Reach' }))
    await user.click(await screen.findByRole('option', { name: 'Internal' }))
    expect(api.updateIngestKeyReach).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining('accept no events until INGEST_URL is set'))
    expect(api.updateIngestKeyReach).not.toHaveBeenCalled()
    confirm.mockRestore()
  })

  it('saves reach after the operator confirms', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    vi.mocked(api.updateIngestKeyReach).mockResolvedValue({
      ...internalKey,
      reach: 'both',
      dsn: 'https://pub:sec@bugs.example.com/2',
    })
    mockKey(internalKey)
    const user = userEvent.setup()
    render(wrap(<IngestKeyDetailPage id="k1" />))
    await screen.findByText('http://pub:sec@ingest.internal/2')
    await user.click(screen.getByRole('combobox', { name: 'Reach' }))
    await user.click(await screen.findByRole('option', { name: 'Both' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(confirm).toHaveBeenCalledWith(expect.stringContaining('public and private listeners'))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/ingest' }))
    confirm.mockRestore()
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateIngestKeyReach).mockRejectedValue(new Error('reach is invalid'))
    render(wrap(<IngestKeyDetailPage id="k1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('reach is invalid')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('shows a load failure separately from not found', async () => {
    vi.mocked(api.ingestKey).mockRejectedValue(new Error('internal error'))
    render(wrap(<IngestKeyDetailPage id="k1" />))
    expect(await screen.findByText(/Could not load this ingest key/)).toBeInTheDocument()
  })

  it('keeps the not-found copy for a missing ingest key', async () => {
    vi.mocked(api.ingestKey).mockRejectedValue(new Error('not found'))
    render(wrap(<IngestKeyDetailPage id="missing" />))
    expect(await screen.findByText('Ingest key not found.')).toBeInTheDocument()
  })
})
