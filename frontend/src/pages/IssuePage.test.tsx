import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { IssueDetail } from '@/lib/api'
import { IssuePage, IssuesBackLink } from './IssuePage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({
    children,
    to,
    params,
  }: {
    children?: ReactNode
    to?: string
    params?: { key?: string }
  }) => <a href={params?.key ? `/projects/${params.key}` : String(to ?? '#')}>{children}</a>,
  useNavigate: () => () => {},
  useRouterState: () => undefined,
}))

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    issue: vi.fn(),
    projects: vi.fn(),
    bootstrap: vi.fn(),
  },
}))

import { api } from '@/lib/api'

describe('IssuesBackLink', () => {
  afterEach(cleanup)

  it('returns to the project issues list when opened from a project', () => {
    render(<IssuesBackLink from="PRD" />)
    expect(screen.getByRole('link', { name: '← Issues' })).toHaveAttribute('href', '/projects/PRD')
  })

  it('returns to the global issues list otherwise', () => {
    render(<IssuesBackLink />)
    expect(screen.getByRole('link', { name: '← Issues' })).toHaveAttribute('href', '/issues')
  })
})

const detail: IssueDetail = {
  issue: {
    id: '00000000-0000-0000-0000-000000000009',
    public_id: 'OPS-9',
    status: 'open',
    title: 'product has no suppliers configured',
    count: 284,
    count_in_current_release: 284,
    first_seen: '2026-01-01T00:00:00Z',
    last_seen: '2026-01-02T00:00:00Z',
    environments: ['staging'],
    handled: false,
    fingerprint: 'fp',
    project_name: 'Ops Errors',
  },
  grouping: {
    fingerprint: 'fp',
    exception_type: 'Error',
    culprit: 'product-syncer',
    message: 'no suppliers',
    normalised_message: 'no suppliers',
    algorithm: 'exception type, culprit, and normalised message',
  },
  events: [],
  tags: [],
  context: [],
  history: [],
  trend: [],
}

describe('IssuePage tabs', () => {
  afterEach(cleanup)

  it('groups Event details under this event and the rest under this issue', async () => {
    vi.mocked(api.issue).mockResolvedValue(detail)
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.bootstrap).mockResolvedValue({ needs_setup: false, user: null })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <IssuePage id="OPS-9" />
      </QueryClientProvider>,
    )

    const list = await screen.findByRole('tablist')
    const text = list.textContent ?? ''
    expect(text.indexOf('This event')).toBeGreaterThanOrEqual(0)
    expect(text.indexOf('This event')).toBeLessThan(text.indexOf('Event details'))
    expect(text.indexOf('Event details')).toBeLessThan(text.indexOf('This issue'))
    expect(text.indexOf('This issue')).toBeLessThan(text.indexOf('Event list'))
    expect(screen.queryByRole('tab', { name: 'This event' })).not.toBeInTheDocument()
    expect(screen.queryByRole('tab', { name: 'This issue' })).not.toBeInTheDocument()

    expect(screen.getByRole('tab', { name: 'Event details' })).toHaveAttribute('data-state', 'active')
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Tags' }))
    expect(screen.getByRole('tab', { name: 'Tags' })).toHaveAttribute('data-state', 'active')
    expect(screen.getByRole('tab', { name: 'Event details' })).toHaveAttribute('data-state', 'inactive')
    expect(screen.getByText('No tags on retained events yet.')).toBeInTheDocument()
  })

  it('does not scroll to a context key when Tags is opened from the tab', async () => {
    const intoView = vi.fn()
    HTMLElement.prototype.scrollIntoView = intoView
    vi.mocked(api.issue).mockResolvedValue({
      ...detail,
      context: [
        {
          key: 'warehouse_id',
          kind: 'spread',
          total: 284,
          distinct: 6,
          values: [{ value: '1', count: 247 }],
        },
      ],
    })
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.bootstrap).mockResolvedValue({ needs_setup: false, user: null })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <IssuePage id="OPS-9" />
      </QueryClientProvider>,
    )

    fireEvent.click(await screen.findByRole('button', { name: '6 warehouses' }))
    expect(intoView).toHaveBeenCalledTimes(1)
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Event details' }))
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Tags' }))
    expect(intoView).toHaveBeenCalledTimes(1)
    expect(screen.getByText('6 distinct / 284 total')).toBeInTheDocument()
  })
})
