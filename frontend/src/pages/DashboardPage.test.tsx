import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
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
    search,
    ...rest
  }: {
    children?: ReactNode
    to?: string
    search?: Record<string, string>
  } & Record<string, unknown>) => {
    const q = search ? `?${new URLSearchParams(search).toString()}` : ''
    return (
      <a href={`${String(to ?? '#')}${q}`} {...rest}>
        {children}
      </a>
    )
  },
}))

vi.mock('@/lib/api', () => ({
  api: {
    dashboard: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function emptyDash(): Dashboard {
  return {
    ingested: { today: 0, this_week: 0, this_month: 0 },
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
    ingested: { today: 1284, this_week: 8102, this_month: 31440 },
    open: 142,
    new_today: 12,
    regressed: 3,
    unassigned_project: 17,
    unassigned_assignee: 47,
    projects: [
      { id: 'p1', key: 'PAY', name: 'Payments', open: 98, muted: 12, resolved: 32 },
      { id: null, key: null, name: 'Unassigned', open: 4, muted: 5, resolved: 8 },
    ],
    assignees: [
      { id: 'u1', name: 'Alice', email: 'alice@example.com', count: 24 },
      { id: null, name: 'Unassigned', email: null, count: 47 },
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
  beforeEach(() => {
    navigate.mockReset()
  })

  it('renders queue and ingest counts and click-through links', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(sampleDash())
    renderPage()
    expect(await screen.findByRole('link', { name: 'Open: 142 issues' })).toHaveAttribute('href', '/issues')
    expect(screen.getByRole('link', { name: 'Unassigned: 47 issues' })).toHaveAttribute(
      'href',
      '/issues?assignee=unassigned',
    )
    expect(screen.getByRole('link', { name: 'No project: 17 issues' })).toHaveAttribute(
      'href',
      '/issues?project=unassigned',
    )
    expect(screen.getByText('New today').closest('a')).toBeNull()
    expect(screen.getByText('Regressed').closest('a')).toBeNull()
    expect(screen.getByText('1,284')).toBeInTheDocument()
    expect(screen.getByText('8,102')).toBeInTheDocument()
    expect(screen.getByText('31,440')).toBeInTheDocument()
    expect(screen.getByText('PAY')).toBeInTheDocument()
    expect(screen.getByText('Alice')).toBeInTheDocument()
  })

  it('navigates from project and assignee rows', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(sampleDash())
    renderPage()
    fireEvent.click(await screen.findByText('PAY'))
    expect(navigate).toHaveBeenCalledWith({ to: '/projects/$key', params: { key: 'PAY' } })
    fireEvent.click(screen.getByText('Alice'))
    expect(navigate).toHaveBeenCalledWith({ to: '/issues', search: { assignee: 'u1' } })
  })

  it('shows empty lists when there are no issues', async () => {
    vi.mocked(api.dashboard).mockResolvedValue(emptyDash())
    renderPage()
    expect(await screen.findAllByText('No issues yet.')).toHaveLength(2)
    expect(screen.getByRole('link', { name: 'Open: 0 issues' })).toBeInTheDocument()
  })
})
