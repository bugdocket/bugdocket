import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import type { ContextGroup, Issue } from '@/lib/api'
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
    issueEvents: vi.fn(),
    issueEvent: vi.fn(),
    issueTrend: vi.fn(),
    issueTags: vi.fn(),
    issueContext: vi.fn(),
    issueHistory: vi.fn(),
    createIssueComment: vi.fn(),
    updateIssueComment: vi.fn(),
    deleteIssueComment: vi.fn(),
    issueDetail: vi.fn(),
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

const issue: Issue = {
  id: '9',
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
  linear_file: 'unassigned',
}

function mockIssueApis(context: ContextGroup[] = [], extra: Partial<Issue> = {}) {
  vi.mocked(api.issue).mockResolvedValue({ ...issue, ...extra })
  vi.mocked(api.issueEvents).mockResolvedValue([])
  vi.mocked(api.issueTrend).mockResolvedValue([])
  vi.mocked(api.issueContext).mockResolvedValue(context)
  vi.mocked(api.issueTags).mockResolvedValue([])
  vi.mocked(api.issueHistory).mockResolvedValue([])
  vi.mocked(api.projects).mockResolvedValue([])
  vi.mocked(api.bootstrap).mockResolvedValue({
    needs_setup: false,
    needs_onboarding: false,
    user: null,
    version: 'dev',
    linear_poll_interval_ms: 30_000,
  })
}

function renderIssuePage(context: ContextGroup[] = [], extra: Partial<Issue> = {}) {
  mockIssueApis(context, extra)
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <IssuePage id="OPS-9" />
      </TooltipProvider>
    </QueryClientProvider>,
  )
}

describe('IssuePage tabs', () => {
  afterEach(cleanup)

  it('groups Event details under this event and the rest under this issue', async () => {
    mockIssueApis()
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
    expect(api.issueTags).not.toHaveBeenCalled()
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Tags' }))
    expect(screen.getByRole('tab', { name: 'Tags' })).toHaveAttribute('data-state', 'active')
    expect(screen.getByRole('tab', { name: 'Event details' })).toHaveAttribute('data-state', 'inactive')
    expect(await screen.findByText('No tags on retained events yet.')).toBeInTheDocument()
    expect(api.issueTags).toHaveBeenCalledWith('OPS-9')
    expect(api.issueDetail).not.toHaveBeenCalled()
  })

  it('loads history and the comment box on the History tab', async () => {
    mockIssueApis()
    vi.mocked(api.issueHistory).mockResolvedValue([
      {
        id: '4',
        kind: 'commented',
        actor_email: 'ada@example.com',
        created_at: '2026-01-02T00:00:00Z',
        body: 'retry later',
        can_edit: true,
        can_delete: true,
      },
    ])
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <IssuePage id="OPS-9" />
      </QueryClientProvider>,
    )

    fireEvent.mouseDown(await screen.findByRole('tab', { name: 'History' }))
    expect(await screen.findByRole('button', { name: 'Comment' })).toBeInTheDocument()
    expect(screen.getByText('retry later')).toBeInTheDocument()
    expect(api.issueHistory).toHaveBeenCalledWith('OPS-9')
  })

  it('loads grouping from the API when the Grouping tab is opened', async () => {
    mockIssueApis()
    vi.mocked(api.issueDetail).mockResolvedValue({
      issue,
      grouping: {
        fingerprint: 'fp',
        exception_type: 'ValueError',
        culprit: 'app.py in charge',
        message: 'user 42 failed',
        normalised_message: 'user <num> failed',
        rewrite_message: 'user <num> failed',
        algorithm: 'default',
        source: 'default',
        matched_rule: '',
        sdk_fingerprint: [],
      },
      events: [],
      tags: [],
      context: [],
      history: [],
      trend: [],
    })
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <TooltipProvider>
          <IssuePage id="OPS-9" />
        </TooltipProvider>
      </QueryClientProvider>,
    )
    fireEvent.mouseDown(await screen.findByRole('tab', { name: 'Grouping' }))
    expect(await screen.findByText('user 42 failed')).toBeInTheDocument()
    expect(screen.getAllByText('user <num> failed').length).toBeGreaterThan(0)
    expect(api.issueDetail).toHaveBeenCalled()
  })

  it('does not scroll to a context key when Tags is opened from the tab', async () => {
    const intoView = vi.fn()
    HTMLElement.prototype.scrollIntoView = intoView
    mockIssueApis([
      {
        key: 'warehouse_id',
        kind: 'spread',
        total: 284,
        distinct: 6,
        values: [{ value: '1', count: 247 }],
      },
    ])
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={client}>
        <IssuePage id="OPS-9" />
      </QueryClientProvider>,
    )

    fireEvent.click(await screen.findByRole('button', { name: '6 warehouses' }))
    expect(await screen.findByText('6 distinct / 284 total')).toBeInTheDocument()
    expect(intoView).toHaveBeenCalledTimes(1)
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Event details' }))
    fireEvent.mouseDown(screen.getByRole('tab', { name: 'Tags' }))
    expect(intoView).toHaveBeenCalledTimes(1)
  })
})

describe('IssuePage header', () => {
  afterEach(cleanup)

  it('puts a shortened culprit under the title and a seen line under the badges', async () => {
    const culprit = 'file:///home/klaas/dev/mksourcemaps/bundled.min.js in bar'
    renderIssuePage([], {
      count: 1,
      count_in_current_release: 1,
      last_release: 'my-project-name@2.3.12',
      culprit,
    })

    expect(await screen.findByRole('heading', { name: 'product has no suppliers configured' })).toBeInTheDocument()
    const line = screen.getByText('bundled.min.js in bar')
    expect(line).toHaveAttribute('tabIndex', '0')
    expect(screen.queryByText(culprit)).not.toBeInTheDocument()
    expect(screen.getByText('Seen 1 time in my-project-name@2.3.12')).toBeInTheDocument()
  })

  it('shows the current-release count when it differs from the lifetime count', async () => {
    renderIssuePage([], {
      count: 284,
      count_in_current_release: 12,
      last_release: '1.4.0',
    })

    expect(await screen.findByText('Seen 284 times · 12 in 1.4.0')).toBeInTheDocument()
  })

  it('keeps Actions on the title row when the title is long', async () => {
    renderIssuePage([], {
      title:
        "ErrorWithContext: Just an error I made up to test the 'contexts' field. Inspired by RTFM at https://develop.sentry.dev/sdk/event-payloads/contexts/",
    })

    const heading = await screen.findByRole('heading', { level: 1 })
    const actions = screen.getByRole('button', { name: 'Actions' })
    expect(heading.parentElement).toHaveClass('min-w-0', 'flex-1')
    expect(heading.parentElement?.parentElement).not.toHaveClass('flex-wrap')
    expect(actions.parentElement).toHaveClass('shrink-0')
    expect(heading.parentElement?.parentElement).toContainElement(actions.parentElement)
  })

  it('links the filed Linear issue under the title', async () => {
    renderIssuePage([], {
      linear_file: 'ready',
      linear_issue_url: 'https://linear.app/acme/issue/PAY-142/cannot-read',
    })
    const link = await screen.findByRole('link', { name: 'Linear · PAY-142' })
    expect(link).toHaveAttribute('href', 'https://linear.app/acme/issue/PAY-142/cannot-read')
    expect(link).toHaveAttribute('target', '_blank')
  })
})
