import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AppearancePage } from './AppearancePage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    bootstrap: vi.fn(),
    updateMe: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const user = {
  id: 'u1',
  organisation_id: 'o1',
  email: 'owner@example.com',
  name: 'Owner',
  role: 'owner' as const,
  has_avatar: false,
  issue_preview: true,
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <AppearancePage />
    </QueryClientProvider>,
  )
}

describe('AppearancePage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    vi.mocked(api.bootstrap).mockResolvedValue({ needs_setup: false, needs_onboarding: false, user, version: 'dev', linear_poll_interval_ms: 30_000 })
    vi.mocked(api.updateMe).mockResolvedValue({ ...user, issue_preview: false })
  })

  it('shows the saved preview preference and patches it', async () => {
    renderPage()
    const box = await screen.findByRole('checkbox', { name: 'Show issue preview' })
    expect(box).toBeChecked()
    await userEvent.click(box)
    expect(api.updateMe).toHaveBeenCalledWith({ issue_preview: false })
  })
})
