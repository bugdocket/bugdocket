import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RoutingRule } from '@/lib/api'
import { RuleDetailPage } from './RuleDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    routingRule: vi.fn(),
    projects: vi.fn(),
    ingestKeys: vi.fn(),
    updateRoutingRule: vi.fn(),
    deleteRoutingRule: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const rule: RoutingRule = {
  id: 'r1',
  name: 'Production → PAY',
  project_id: 'p1',
  project_name: 'Payments',
  position: 0,
  enabled: true,
  conditions: { all: [{ field: 'environment', value: 'production', op: 'eq' }] },
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('RuleDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.routingRule).mockResolvedValue(rule)
    vi.mocked(api.projects).mockResolvedValue([
      {
        id: 'p1',
        name: 'Payments',
        slug: 'payments',
        key: 'PAY',
        team_id: 't1',
        team_name: 'Ops',
        is_default: true,
        archived: false,
        open_count: 0,
        slack_quiet_environments: [],
      },
    ])
    vi.mocked(api.ingestKeys).mockResolvedValue([])
    vi.mocked(api.updateRoutingRule).mockResolvedValue(rule)
  })

  it('returns to the routing list after a successful save', async () => {
    render(wrap(<RuleDetailPage id="r1" />))
    expect(await screen.findByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    expect(screen.getByRole('link', { name: 'Routing' })).toHaveAttribute('href', '/settings/rules')
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/rules' }))
    expect(api.updateRoutingRule).toHaveBeenCalled()
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateRoutingRule).mockRejectedValue(new Error('name is required'))
    render(wrap(<RuleDetailPage id="r1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByText('name is required')).toBeInTheDocument()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('returns to the routing list on cancel without saving', async () => {
    render(wrap(<RuleDetailPage id="r1" />))
    await screen.findByRole('button', { name: 'Save' })
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/rules' })
    expect(api.updateRoutingRule).not.toHaveBeenCalled()
  })

  it('keeps not-found copy for a missing rule and a load sentence for other failures', async () => {
    vi.mocked(api.routingRule).mockRejectedValue(new Error('not found'))
    const { unmount } = render(wrap(<RuleDetailPage id="missing" />))
    expect(await screen.findByText('Rule not found.')).toBeInTheDocument()
    unmount()
    vi.mocked(api.routingRule).mockRejectedValue(new Error('internal error'))
    render(wrap(<RuleDetailPage id="r1" />))
    expect(await screen.findByText(/Could not load this rule/)).toBeInTheDocument()
  })
})
