import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { OrgPage } from './OrgPage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    org: vi.fn(),
    projects: vi.fn(),
    updateOrg: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('OrgPage', () => {
  beforeEach(() => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      linear_api_key: null,
    })
    vi.mocked(api.projects).mockResolvedValue([])
  })

  it('lets you show and hide the Linear API key', async () => {
    render(wrap(<OrgPage />))
    expect(await screen.findByRole('heading', { name: 'Organisation' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    const linear = await screen.findByPlaceholderText('lin_api_…')
    fireEvent.change(linear, { target: { value: 'lin_api_secret' } })
    expect(linear).toHaveAttribute('type', 'password')
    fireEvent.click(screen.getByRole('button', { name: 'Show Linear API key' }))
    expect(linear).toHaveAttribute('type', 'text')
    expect(linear).toHaveValue('lin_api_secret')
    fireEvent.click(screen.getByRole('button', { name: 'Hide Linear API key' }))
    expect(linear).toHaveAttribute('type', 'password')
  })
})
