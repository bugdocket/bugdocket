import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SetupPage } from './SetupPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
}))

vi.mock('@/lib/api', () => ({
  api: {
    setup: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('SetupPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.setup).mockResolvedValue({
      dsn: 'http://pub:sec@127.0.0.1:8080/1',
      project_key: 'APP',
      user: {
        id: 'u1',
        organisation_id: 'o1',
        email: 'admin@bugdocket',
        name: 'Owner',
        role: 'owner',
        has_avatar: false,
        issue_preview: true,
      },
    })
  })

  it('rejects mismatched passwords without calling the API', async () => {
    const { container } = render(wrap(<SetupPage />))
    fillSetup(container, 'password12', 'password99')
    fireEvent.click(screen.getByRole('button', { name: 'Create install' }))
    expect(await screen.findByText('Passwords do not match')).toBeInTheDocument()
    expect(api.setup).not.toHaveBeenCalled()
  })

  it('creates the install and opens the issue list', async () => {
    const { container } = render(wrap(<SetupPage />))
    fillSetup(container, 'password12', 'password12')
    fireEvent.click(screen.getByRole('button', { name: 'Create install' }))
    await waitFor(() =>
      expect(api.setup).toHaveBeenCalledWith({
        name: 'Owner',
        password: 'password12',
        org_name: 'My team',
        team_name: 'Engineering',
        project_name: 'App',
        project_key: 'APP',
      }),
    )
    expect(navigate).toHaveBeenCalledWith({ to: '/issues' })
  })
})

function fillSetup(container: HTMLElement, password: string, confirm: string) {
  const inputs = container.querySelectorAll('input')
  fireEvent.change(inputs[0], { target: { value: 'Owner' } })
  fireEvent.change(inputs[1], { target: { value: password } })
  fireEvent.change(inputs[2], { target: { value: confirm } })
}
