import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TeamNewPage } from './TeamNewPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: { createTeam: vi.fn() },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('TeamNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.createTeam).mockResolvedValue({
      id: 't2',
      name: 'Platform',
      slug: 'platform',
      archived: false,
      member_count: 0,
      project_count: 0,
    })
  })

  it('creates a team', async () => {
    render(wrap(<TeamNewPage />))
    fireEvent.change(screen.getByPlaceholderText('Platform'), { target: { value: 'Platform' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    await waitFor(() => expect(api.createTeam).toHaveBeenCalledWith('Platform'))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/teams/$id', params: { id: 't2' } })
  })

  it('shows a create error', async () => {
    vi.mocked(api.createTeam).mockRejectedValue(new Error('name is required'))
    render(wrap(<TeamNewPage />))
    fireEvent.change(screen.getByPlaceholderText('Platform'), { target: { value: 'Platform' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(await screen.findByText('name is required')).toBeInTheDocument()
  })
})
