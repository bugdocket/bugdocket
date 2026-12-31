import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Organisation } from '@/lib/api'
import { OrgPage } from './OrgPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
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

const org: Organisation = {
  id: 'o1',
  name: 'Bezos',
  default_project_id: null,
  slack_bot_token: 'xoxb-secret',
  slack_channel_id: '#alerts',
  slack_notify_resolved: true,
  slack_notify_assigned: false,
  slack_notify_muted: false,
  slack_notify_commented: false,
  slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
  linear_sync_comments: false,
  linear_poll_interval_seconds: 30,
  linear_api_key: 'lin_api_saved',
  linear_team_id: 'eng',
  linear_team_name: 'Engineering',
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('OrgPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.org).mockResolvedValue(org)
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.updateOrg).mockResolvedValue(org)
  })

  it('edits the name and default project', async () => {
    render(wrap(<OrgPage />))
    expect(await screen.findByRole('heading', { name: 'Organisation' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Settings' })).toHaveAttribute('href', '/settings')
    expect(screen.queryByPlaceholderText('lin_api_…')).not.toBeInTheDocument()
    expect(screen.queryByRole('combobox', { name: 'Default Linear team' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings' })
  })

  it('keeps Linear and Slack when the organisation is saved', async () => {
    render(wrap(<OrgPage />))
    fireEvent.change(await screen.findByDisplayValue('Bezos'), { target: { value: 'Acme Ltd' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith({
        name: 'Acme Ltd',
        default_project_id: null,
        linear_api_key: 'lin_api_saved',
        linear_team_id: 'eng',
        slack_bot_token: 'xoxb-secret',
        slack_channel_id: '#alerts',
        slack_notify_resolved: true,
        slack_notify_assigned: false,
        slack_notify_muted: false,
        slack_notify_commented: false,
        slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
        linear_sync_comments: false,
        linear_poll_interval_seconds: 30,
      }),
    )
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings' }))
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.updateOrg).mockRejectedValue(new Error('name is required'))
    render(wrap(<OrgPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('name is required')
    expect(navigate).not.toHaveBeenCalled()
  })

  it('hides the form when the organisation fails to load', async () => {
    vi.mocked(api.org).mockRejectedValue(new Error('internal error'))
    render(wrap(<OrgPage />))
    expect(await screen.findByText('Could not load organisation.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Save' })).not.toBeInTheDocument()
  })
})
