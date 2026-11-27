import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Issue, IssueEventPreview } from '@/lib/api'
import { IssueInspector } from './IssueInspector'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
}))

vi.mock('@/components/IssueActions', () => ({
  IssueActions: () => null,
}))

vi.mock('@/lib/api', () => ({
  api: {
    issue: vi.fn(),
    issueEventPreview: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const issue = {
  id: '00000000-0000-0000-0000-000000000001',
  public_id: 'APP-1',
  status: 'open',
  title: 'ValueError: boom',
  count: 12,
  count_in_current_release: 12,
  first_seen: '2026-01-01T00:00:00Z',
  last_seen: '2026-01-02T00:00:00Z',
  last_environment: 'production',
  environments: ['production'],
  handled: false,
  fingerprint: 'fp',
} as Issue

const preview: IssueEventPreview = {
  event_id: 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
  timestamp: '2026-01-02T00:00:00Z',
  exceptions: [
    {
      type: 'ValueError',
      value: 'boom',
      frames: [{ filename: 'app.py', function: 'charge', lineno: 10, in_app: true }],
    },
  ],
}

describe('IssueInspector', () => {
  afterEach(cleanup)

  it('loads the compact event and not the issue aggregate', async () => {
    vi.mocked(api.issueEventPreview).mockResolvedValue(preview)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <IssueInspector issue={issue} />
      </QueryClientProvider>,
    )

    expect(await screen.findByText(/app\.py, line 10/)).toBeInTheDocument()
    expect(screen.getByText('12 events')).toBeInTheDocument()
    expect(api.issueEventPreview).toHaveBeenCalledWith('APP-1')
    expect(api.issue).not.toHaveBeenCalled()
  })
})
