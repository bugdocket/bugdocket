import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TeamDetailPage } from './TeamDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    team: vi.fn(),
    org: vi.fn(),
    linearTeams: vi.fn(),
    updateTeam: vi.fn(),
    archiveTeam: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const team = {
  id: 't1',
  name: 'Payments',
  slug: 'payments',
  linear_team_id: null,
  linear_team_name: null,
  archived: false,
  member_count: 2,
  project_count: 1,
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('TeamDetailPage Linear team', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.team).mockResolvedValue(team)
    vi.mocked(api.linearTeams).mockResolvedValue([
      { id: 'eng', name: 'Engineering' },
      { id: 'plat', name: 'Platform' },
    ])
    vi.mocked(api.updateTeam).mockResolvedValue(team)
  })

  it('is disabled until the organisation has a Linear API key', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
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
      linear_team_id: null,
      linear_team_name: null,
    })
    render(wrap(<TeamDetailPage id="t1" />))
    const picker = await screen.findByRole('combobox', { name: 'Linear team' })
    expect(picker).toBeDisabled()
    expect(screen.getByText('Add Linear under Integrations first.')).toBeInTheDocument()
    expect(api.linearTeams).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/teams' })
  })

  it('offers the organisation default and the Linear teams', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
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
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    render(wrap(<TeamDetailPage id="t1" />))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Linear team' })).toBeEnabled())
    expect(screen.getByRole('combobox', { name: 'Linear team' })).toHaveTextContent('Organisation default (Engineering)')
    expect(screen.getByText('Issues on this team are filed to this Linear team.')).toBeInTheDocument()
  })

  it('returns to the teams list after a successful save', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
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
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    render(wrap(<TeamDetailPage id="t1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/teams' }))
  })

  it('stays on the page when save fails', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Acme',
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
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    vi.mocked(api.updateTeam).mockRejectedValue(new Error('name is required'))
    render(wrap(<TeamDetailPage id="t1" />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('name is required')
    expect(navigate).not.toHaveBeenCalled()
  })

  it('shows a load failure separately from not found', async () => {
    vi.mocked(api.team).mockRejectedValue(new Error('internal error'))
    render(wrap(<TeamDetailPage id="t1" />))
    expect(await screen.findByText(/Could not load this team/)).toBeInTheDocument()
  })

  it('keeps the not-found copy for a missing team', async () => {
    vi.mocked(api.team).mockRejectedValue(new Error('not found'))
    render(wrap(<TeamDetailPage id="missing" />))
    expect(await screen.findByText('Team not found.')).toBeInTheDocument()
  })
})
