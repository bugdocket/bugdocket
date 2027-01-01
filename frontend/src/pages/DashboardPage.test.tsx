import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Dashboard } from '@/lib/api'
import { DashboardPage } from './DashboardPage'

const navigate = vi.fn()

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({
    children,
    to,
    params,
  }: {
    children?: ReactNode
    to?: string
    params?: { key?: string }
  }) => <a href={params?.key ? `/projects/${params.key}` : String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    dashboard: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function daily(last = 0): Dashboard['ingested']['daily'] {
  return Array.from({ length: 30 }, (_, i) => ({
    date: `2026-10-${String(i + 1).padStart(2, '0')}`,
    count: i === 29 ? last : 0,
  }))
}

function emptyDash(): Dashboard {
  return {
    ingested: {
      today: 0,
      today_prev: 0,
      this_week: 0,
      this_week_prev: 0,
      this_month: 0,
      this_month_prev: 0,
      daily: daily(0),
    },
    open: 0,
    new_today: 0,
    regressed: 0,
    unassigned_project: 0,
    unassigned_assignee: 0,
    projects: [],
    assignees: [],
  }
}

function sampleDash(): Dashboard {
  return {
    ingested: {
      today: 1284,
      today_prev: 1100,
      this_week: 8102,
      this_week_prev: 9000,
      this_month: 31440,
      this_month_prev: 28000,
      daily: daily(1284),
    },
    open: 142,
    new_today: 12,
    regressed: 3,
    unassigned_project: 17,
    unassigned_assignee: 47,
    projects: [
      { id: 'p1', key: 'PAY', name: 'Payments', open: 98, muted: 12, resolved: 32, archived: 2 },
      { id: null, key: null, name: 'Unassigned', open: 4, muted: 5, resolved: 8, archived: 0 },
    ],
    assignees: [
      { id: 'u1', name: 'Alice', email: 'alice@example.com', has_avatar: true, teams: ['Engineering'], count: 24 },
      { id: null, name: 'Unassigned', email: null, has_avatar: false, teams: [], count: 47 },
    ],
  }
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <DashboardPage />
    </QueryClientProvider>,
  )
}

describe('DashboardPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
  })

  it('renders ingest and issue sections with click-through', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(sampleDash())
    const { container } = renderPage()
    expect(await screen.findByRole('heading', { name: 'Events ingested' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Issues' })).toBeInTheDocument()
    expect(screen.queryByText('Windows are UTC.')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Open: 142 issues' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Unassigned: 47 issues' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'No project: 17 issues' })).toBeInTheDocument()
    expect(screen.getByText('1,284')).toBeInTheDocument()
    expect(screen.getByLabelText('up 17% vs yesterday')).toBeInTheDocument()
    expect(screen.getByLabelText('down 10% vs last week')).toBeInTheDocument()
    expect(screen.getByLabelText('Today compared with yesterday')).toBeInTheDocument()
    expect(screen.getByText('1,100 yesterday')).toBeInTheDocument()
    expect(screen.getByText('Last 30 days')).toBeInTheDocument()
    expect(screen.getByLabelText('Events ingested per day, last 30 days')).toBeInTheDocument()
    expect(screen.getByText('PAY')).toBeInTheDocument()
    expect(screen.getByText('Alice')).toBeInTheDocument()
    expect(container.getElementsByClassName('corner-mark')).toHaveLength(9)
    expect(screen.getByTitle('Alice')).toHaveAttribute('src', '/api/users/u1/avatar')
    expect(screen.getByText('Engineering')).toBeInTheDocument()
  })

  it('navigates from project and assignee rows', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(sampleDash())
    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'PAY Payments' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/projects/$key', params: { key: 'PAY' } })
    fireEvent.click(screen.getByRole('button', { name: 'Alice' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/issues', search: { assignee: 'u1' } })
  })

  it('shows empty lists when there are no issues', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(emptyDash())
    const { container } = renderPage()
    expect(await screen.findAllByText('No issues yet.')).toHaveLength(2)
    expect(container.getElementsByClassName('corner-mark')).toHaveLength(9)
    expect(screen.getByRole('button', { name: 'Open: 0 issues' })).toBeInTheDocument()
    expect(screen.getByLabelText('same as yesterday')).toBeInTheDocument()
    expect(screen.getByText('0 yesterday')).toBeInTheDocument()
  })

  it('shows a fetch failure and retries', async () => {
    vi.mocked(api.dashboard).mockRejectedValueOnce(new Error('internal error')).mockResolvedValueOnce(emptyDash())
    renderPage()
    expect(await screen.findByText('internal error')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByRole('heading', { name: 'Events ingested' })).toBeInTheDocument()
  })
})
