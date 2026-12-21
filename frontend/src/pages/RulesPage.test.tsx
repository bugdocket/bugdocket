import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RoutingRule } from '@/lib/api'
import { RulesPage } from './RulesPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    routingRules: vi.fn(),
    reorderRoutingRules: vi.fn(),
    deleteRoutingRule: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const first: RoutingRule = {
  id: 'r1',
  name: 'Production → PAY',
  project_id: 'p1',
  project_name: 'Payments',
  position: 0,
  enabled: true,
  conditions: { all: [{ field: 'environment', value: 'production', op: 'eq' }] },
}

const second: RoutingRule = {
  id: 'r2',
  name: 'Billing tag',
  project_id: 'p1',
  project_name: 'Payments',
  position: 1,
  enabled: false,
  conditions: { all: [{ field: 'tag', key: 'service', value: 'billing', op: 'eq' }] },
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('RulesPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.routingRules).mockResolvedValue([first, second])
    vi.mocked(api.reorderRoutingRules).mockResolvedValue({ ok: true })
    vi.mocked(api.deleteRoutingRule).mockResolvedValue({ ok: true })
  })

  it('lists routing rules in order and explains first-match', async () => {
    render(wrap(<RulesPage />))
    expect(await screen.findByRole('button', { name: 'Production → PAY' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Billing tag' })).toBeInTheDocument()
    expect(screen.getByText(/First matching rule wins/)).toBeInTheDocument()
    expect(screen.getByText('disabled')).toBeInTheDocument()
    expect(screen.getByText(/environment=production/)).toBeInTheDocument()
  })

  it('reorders rules and opens the new-rule page', async () => {
    render(wrap(<RulesPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Move Billing tag up' }))
    await waitFor(() => expect(api.reorderRoutingRules).toHaveBeenCalledWith(['r2', 'r1']))
    await userEvent.click(screen.getByRole('button', { name: 'Actions' }))
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Add rule' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/rules/new' })
  })
})
