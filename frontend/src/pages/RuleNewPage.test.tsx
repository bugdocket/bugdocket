import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Project, RoutingRule } from '@/lib/api'
import { RuleNewPage } from './RuleNewPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
    ingestKeys: vi.fn(),
    createRoutingRule: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const project: Project = {
  id: 'p1',
  name: 'Payments',
  slug: 'payments',
  key: 'PAY',
  team_id: 't1',
  team_name: 'Engineering',
  is_default: false,
  archived: false,
  open_count: 0,
  slack_quiet_environments: [],
}

const created: RoutingRule = {
  id: 'r1',
  name: 'staging to pay',
  project_id: 'p1',
  project_name: 'Payments',
  position: 0,
  enabled: true,
  conditions: { all: [{ field: 'environment', value: 'staging', op: 'eq' }] },
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('RuleNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.projects).mockResolvedValue([project])
    vi.mocked(api.ingestKeys).mockResolvedValue([])
    vi.mocked(api.createRoutingRule).mockResolvedValue(created)
  })

  it('keeps Add disabled until a destination is chosen', async () => {
    render(wrap(<RuleNewPage />))
    expect(await screen.findByRole('button', { name: 'Add' })).toBeDisabled()
    expect(screen.getByText('If all of these match')).toBeInTheDocument()
  })

  it('cancels back to the routing list', async () => {
    const user = userEvent.setup()
    render(wrap(<RuleNewPage />))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/rules' })
    expect(api.createRoutingRule).not.toHaveBeenCalled()
  })

  it('creates a routing rule for the chosen project', async () => {
    const user = userEvent.setup()
    render(wrap(<RuleNewPage />))
    await user.type(screen.getAllByRole('textbox')[0], 'staging to pay')
    await user.clear(screen.getByPlaceholderText('value'))
    await user.type(screen.getByPlaceholderText('value'), 'staging')
    await user.click(await screen.findByRole('combobox', { name: 'Destination' }))
    await user.click(await screen.findByRole('option', { name: 'PAY · Payments' }))
    await user.click(screen.getByRole('button', { name: 'Add' }))
    await waitFor(() =>
      expect(api.createRoutingRule).toHaveBeenCalledWith({
        name: 'staging to pay',
        project_id: 'p1',
        enabled: true,
        conditions: { all: [{ field: 'environment', value: 'staging', op: 'eq' }] },
      }),
    )
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/rules/$id', params: { id: 'r1' } })
  })
})
