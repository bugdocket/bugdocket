import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { OrgPage } from './OrgPage'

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
      linear_api_key: null,
    })
    vi.mocked(api.projects).mockResolvedValue([])
  })

  it('alerts when Slack rejects the bot token', async () => {
    vi.mocked(api.updateOrg).mockRejectedValue(
      new Error('Slack bot token is missing chat:write. Add chat:write under Bot Token Scopes, reinstall the app, and paste the new token'),
    )
    render(wrap(<OrgPage />))
    const token = await screen.findByPlaceholderText('xoxb-…')
    fireEvent.change(token, { target: { value: 'xoxb-no-chat' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('missing chat:write')
    await waitFor(() => expect(api.updateOrg).toHaveBeenCalled())
  })
})
