import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { SettingsLayout } from './SettingsLayout'

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children?: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@tanstack/react-router', () => ({
  Outlet: () => <div>settings-outlet</div>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const owner = {
  id: 'u1',
  organisation_id: 'o1',
  email: 'owner@example.com',
  name: 'Owner',
  role: 'owner' as const,
  has_avatar: false,
  issue_preview: true,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('SettingsLayout', () => {
  beforeEach(() => {
    vi.mocked(api.bootstrap).mockReset()
  })

  it('blocks members from organisation settings', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
      user: { ...owner, role: 'member', email: 'member@example.com', name: 'Member' },
    })
    render(wrap(<SettingsLayout />))
    expect(await screen.findByText('Only owners can change organisation settings.')).toBeInTheDocument()
    expect(screen.queryByText('settings-outlet')).not.toBeInTheDocument()
  })

  it('renders settings pages for owners', async () => {
    vi.mocked(api.bootstrap).mockResolvedValue({
      needs_setup: false,
      needs_onboarding: false,
      version: 'dev',
      linear_poll_interval_ms: 30_000,
      user: owner,
    })
    render(wrap(<SettingsLayout />))
    expect(await screen.findByText('settings-outlet')).toBeInTheDocument()
  })
})
