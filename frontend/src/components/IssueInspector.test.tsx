import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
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
    users: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const issue = {
  id: '1',
  public_id: 'APP-1',
  status: 'open',
  title: 'ValueError: boom',
  culprit: 'src/app.py in charge',
  count: 12,
  count_in_current_release: 4,
  first_seen: '2026-01-01T00:00:00Z',
  last_seen: '2026-01-02T00:00:00Z',
  last_environment: 'production',
  last_release: '1.2.0',
  environments: ['production'],
  handled: false,
  fingerprint: 'fp',
  assignee_id: 'u1',
  linear_issue_url: 'https://linear.app/acme/issue/ENG-9/boom',
  linear_file: 'ready',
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

function renderInspector(current: Issue = issue) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <IssueInspector issue={current} />
    </QueryClientProvider>,
  )
}

describe('IssueInspector', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.issueEventPreview).mockResolvedValue(preview)
    vi.mocked(api.users).mockResolvedValue([
      {
        id: 'u1',
        name: 'Jane Doe',
        email: 'jane@example.com',
        role: 'member',
        disabled: false,
        has_avatar: false,
        team_ids: [],
        team_names: [],
        created_at: '2026-01-01T00:00:00Z',
      },
    ])
  })

  it('loads the compact event and not the issue aggregate', async () => {
    renderInspector()

    expect(await screen.findByText(/app\.py, line 10/)).toBeInTheDocument()
    expect(screen.getByText('Seen 12 times · 4 in 1.2.0')).toBeInTheDocument()
    expect(api.issueEventPreview).toHaveBeenCalledWith('APP-1')
    expect(api.issue).not.toHaveBeenCalled()
  })

  it('shows culprit, first seen, assignee, and the Linear link', async () => {
    renderInspector()
    expect(await screen.findByText('app.py in charge')).toBeInTheDocument()
    expect(screen.getByText(/First seen/)).toBeInTheDocument()
    expect(screen.getByText(/Last seen/)).toBeInTheDocument()
    expect(await screen.findByText('Assigned to Jane Doe')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Linear · ENG-9' })).toHaveAttribute(
      'href',
      'https://linear.app/acme/issue/ENG-9/boom',
    )
  })

  it('falls back to the in-app frame when the preview has no stack', async () => {
    vi.mocked(api.issueEventPreview).mockResolvedValue({
      ...preview,
      exceptions: [],
      in_app_frame: 'app.py in charge',
    })
    renderInspector({ ...issue, culprit: null, assignee_id: null, linear_issue_url: null })
    expect(await screen.findByText('app.py in charge')).toBeInTheDocument()
  })

  it('shows a preview fetch failure', async () => {
    vi.mocked(api.issueEventPreview).mockRejectedValue(new Error(''))
    renderInspector()
    expect(await screen.findByText('Could not load the event preview. Try again.')).toBeInTheDocument()
  })
})
