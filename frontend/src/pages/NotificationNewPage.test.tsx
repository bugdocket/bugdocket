import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { NotificationNewPage } from './NotificationNewPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    org: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('NotificationNewPage', () => {
  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: null,
      slack_bot_token: null,
      slack_channel_id: null,
      slack_notify_resolved: false,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: null,
    })
  })

  it('sends you to Slack config', async () => {
    render(wrap(<NotificationNewPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Add Slack' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/notifications/slack' })
  })
})
