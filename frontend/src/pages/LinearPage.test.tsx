import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { LinearPage } from './LinearPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    org: vi.fn(),
    updateOrg: vi.fn(),
    linearTeams: vi.fn(),
    previewLinearTeams: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('LinearPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: 'p1',
      slack_bot_token: 'xoxb-secret',
      slack_channel_id: '#alerts',
      slack_notify_resolved: true,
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
    vi.mocked(api.previewLinearTeams).mockResolvedValue([
      { id: 'eng', name: 'Engineering' },
      { id: 'plat', name: 'Platform' },
    ])
    vi.mocked(api.updateOrg).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: 'p1',
      slack_bot_token: 'xoxb-secret',
      slack_channel_id: '#alerts',
      slack_notify_resolved: true,
      slack_notify_assigned: false,
      slack_notify_muted: false,
      slack_notify_commented: false,
      slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'count', 'link'],
      linear_sync_comments: false,
      linear_poll_interval_seconds: 30,
      linear_api_key: 'lin_api_secret',
      linear_team_id: null,
      linear_team_name: null,
    })
  })

  it('lets you show and hide the Linear API key', async () => {
    render(wrap(<LinearPage />))
    expect(await screen.findByRole('heading', { name: 'Linear' })).toBeInTheDocument()
    expect(screen.getByText(/owner and the done state stay in sync/)).toBeInTheDocument()
    expect(screen.getByText(/People match by email/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Integrations' })).toHaveAttribute('href', '/settings/integrations')
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/integrations' })
    const linear = await screen.findByPlaceholderText('lin_api_…')
    fireEvent.change(linear, { target: { value: 'lin_api_secret' } })
    expect(linear).toHaveAttribute('type', 'password')
    fireEvent.click(screen.getByRole('button', { name: 'Show Linear API key' }))
    expect(linear).toHaveAttribute('type', 'text')
    expect(linear).toHaveValue('lin_api_secret')
    fireEvent.click(screen.getByRole('button', { name: 'Hide Linear API key' }))
    expect(linear).toHaveAttribute('type', 'password')
  })

  it('keeps the default Linear team disabled until a key is pasted', async () => {
    render(wrap(<LinearPage />))
    const team = await screen.findByRole('combobox', { name: 'Default Linear team' })
    expect(team).toBeDisabled()
    expect(api.previewLinearTeams).not.toHaveBeenCalled()
  })

  it('loads Linear teams from a pasted key before save', async () => {
    render(wrap(<LinearPage />))
    fireEvent.change(await screen.findByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_secret' } })
    await waitFor(() => expect(api.previewLinearTeams).toHaveBeenCalledWith('lin_api_secret'))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Default Linear team' })).toBeEnabled())
    const user = userEvent.setup()
    await user.click(screen.getByRole('combobox', { name: 'Default Linear team' }))
    expect(await screen.findByRole('option', { name: 'Engineering' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'Platform' })).toBeInTheDocument()
  })

  it('saves a team chosen from the pasted key', async () => {
    render(wrap(<LinearPage />))
    fireEvent.change(await screen.findByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_secret' } })
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Default Linear team' })).toBeEnabled())
    const user = userEvent.setup()
    await user.click(screen.getByRole('combobox', { name: 'Default Linear team' }))
    await user.click(await screen.findByRole('option', { name: 'Engineering' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          linear_api_key: 'lin_api_secret',
          linear_team_id: 'eng',
        }),
      ),
    )
  })

  it('keeps the team list disabled when Linear rejects the pasted key', async () => {
    vi.mocked(api.previewLinearTeams).mockRejectedValue(new Error('Linear rejected the API key'))
    render(wrap(<LinearPage />))
    fireEvent.change(await screen.findByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_nope' } })
    expect(await screen.findByText('Linear rejected the API key')).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Default Linear team' })).toBeDisabled()
  })

  it('reloads teams from a changed key before save', async () => {
    vi.mocked(api.org).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: 'p1',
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
    })
    render(wrap(<LinearPage />))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Default Linear team' })).toBeEnabled())
    const team = screen.getByRole('combobox', { name: 'Default Linear team' })
    expect(team).toHaveTextContent('Engineering')
    fireEvent.change(screen.getByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_new' } })
    expect(team).toBeDisabled()
    await waitFor(() => expect(api.previewLinearTeams).toHaveBeenCalledWith('lin_api_new'))
    await waitFor(() => expect(team).toBeEnabled())
  })

  it('keeps the organisation name, default project, and Slack when Linear is saved', async () => {
    render(wrap(<LinearPage />))
    fireEvent.change(await screen.findByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_secret' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith({
        name: 'Bezos',
        default_project_id: 'p1',
        linear_api_key: 'lin_api_secret',
        linear_team_id: '',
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
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/integrations' }))
  })

  it('defaults the Linear read interval to 30 seconds and can save another value', async () => {
    render(wrap(<LinearPage />))
    const interval = await screen.findByRole('spinbutton', { name: 'Read Linear every (seconds)' })
    expect(interval).toHaveValue(30)
    fireEvent.change(interval, { target: { value: '15' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          linear_poll_interval_seconds: 15,
        }),
      ),
    )
  })

  it('lets you copy new comments to Linear', async () => {
    render(wrap(<LinearPage />))
    const box = await screen.findByRole('checkbox', { name: 'Copy comments to Linear' })
    expect(box).not.toBeChecked()
    fireEvent.click(box)
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          linear_sync_comments: true,
          slack_notify_commented: false,
        }),
      ),
    )
  })

  it('stays on the page when Linear rejects the API key', async () => {
    vi.mocked(api.updateOrg).mockRejectedValue(new Error('Linear rejected the API key'))
    render(wrap(<LinearPage />))
    fireEvent.change(await screen.findByPlaceholderText('lin_api_…'), { target: { value: 'lin_api_nope' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Linear rejected the API key')
    expect(navigate).not.toHaveBeenCalled()
  })
})
