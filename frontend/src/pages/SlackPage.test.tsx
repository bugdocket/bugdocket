import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SlackPage } from './SlackPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    org: vi.fn(),
    updateOrg: vi.fn(),
    previewSlackChannels: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('SlackPage', () => {
  afterEach(cleanup)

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
      linear_api_key: 'lin_api_e2e',
      linear_team_id: 'eng',
      linear_team_name: 'Engineering',
    })
    vi.mocked(api.previewSlackChannels).mockResolvedValue([
      { id: 'C1', name: 'alerts' },
      { id: 'C2', name: 'app-alerts' },
    ])
    vi.mocked(api.updateOrg).mockResolvedValue({
      id: 'o1',
      name: 'Bezos',
      default_project_id: null,
      slack_bot_token: 'xoxb-secret',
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
  })

  it('lets you show and hide the Slack bot token', async () => {
    render(wrap(<SlackPage />))
    const slack = await screen.findByPlaceholderText('xoxb-…')
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/notifications' })
    fireEvent.change(slack, { target: { value: 'xoxb-secret' } })
    expect(slack).toHaveAttribute('type', 'password')
    fireEvent.click(screen.getByRole('button', { name: 'Show Slack bot token' }))
    expect(slack).toHaveAttribute('type', 'text')
    expect(slack).toHaveValue('xoxb-secret')
    fireEvent.click(screen.getByRole('button', { name: 'Hide Slack bot token' }))
    expect(slack).toHaveAttribute('type', 'password')
  })

  it('alerts when Slack rejects the bot token', async () => {
    vi.mocked(api.updateOrg).mockRejectedValue(
      new Error('Slack bot token is missing chat:write, channels:read. Add chat:write, channels:read under Bot Token Scopes, reinstall the app, and paste the new token'),
    )
    render(wrap(<SlackPage />))
    const token = await screen.findByPlaceholderText('xoxb-…')
    fireEvent.change(token, { target: { value: 'xoxb-no-chat' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('missing chat:write')
    await waitFor(() => expect(api.updateOrg).toHaveBeenCalled())
    expect(navigate).not.toHaveBeenCalled()
  })

  it('sends the saved Linear team when Slack is saved', async () => {
    render(wrap(<SlackPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          linear_api_key: 'lin_api_e2e',
          linear_team_id: 'eng',
        }),
      ),
    )
  })

  it('lets you exclude issue fields from the Slack message', async () => {
    render(wrap(<SlackPage />))
    const count = await screen.findByRole('checkbox', { name: 'Count' })
    expect(count).toBeChecked()
    fireEvent.click(count)
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          slack_message_fields: ['title', 'team', 'service', 'environment', 'release', 'frame', 'assignee', 'link'],
        }),
      ),
    )
  })

  it('lets you notify Slack when a comment is added', async () => {
    render(wrap(<SlackPage />))
    const box = await screen.findByRole('checkbox', { name: 'When a comment is added or edited' })
    expect(box).not.toBeChecked()
    fireEvent.click(box)
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          slack_notify_commented: true,
          linear_sync_comments: false,
        }),
      ),
    )
  })

  it('suggests Slack channels from a pasted bot token', async () => {
    render(wrap(<SlackPage />))
    const token = await screen.findByPlaceholderText('xoxb-…')
    fireEvent.change(token, { target: { value: 'not-a-bot-token' } })
    expect(api.previewSlackChannels).not.toHaveBeenCalled()
    fireEvent.change(token, { target: { value: 'xoxb-secret' } })
    await waitFor(() => expect(api.previewSlackChannels).toHaveBeenCalledWith('xoxb-secret'))
    await waitFor(() => expect(document.querySelector('#slack-default-channels option[value="#alerts"]')).toBeTruthy())
    expect(document.querySelector('#slack-default-channels option[value="#app-alerts"]')).toBeTruthy()
    fireEvent.change(screen.getByPlaceholderText('C… or #alerts'), { target: { value: '#alerts' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.updateOrg).toHaveBeenCalledWith(
        expect.objectContaining({
          slack_bot_token: 'xoxb-secret',
          slack_channel_id: '#alerts',
        }),
      ),
    )
  })

  it('keeps the channel field usable when Slack rejects the pasted token', async () => {
    vi.mocked(api.previewSlackChannels).mockRejectedValue(new Error('Slack rejected the bot token'))
    render(wrap(<SlackPage />))
    fireEvent.change(await screen.findByPlaceholderText('xoxb-…'), { target: { value: 'xoxb-bad' } })
    expect(await screen.findByText('Slack rejected the bot token')).toBeInTheDocument()
    const channel = screen.getByPlaceholderText('C… or #alerts')
    fireEvent.change(channel, { target: { value: '#alerts' } })
    expect(channel).toHaveValue('#alerts')
  })

  it('returns to the notifications list after a successful save', async () => {
    render(wrap(<SlackPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith({ to: '/settings/notifications' }))
  })
})
