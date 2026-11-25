import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { IssuesPage } from './IssuesPage'

vi.mock('@/components/Shell', () => ({
  Shell: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('@/components/IssueList', () => ({
  IssueList: () => <div>list</div>,
  DEFAULT_PAGE_SIZE: 25,
}))

vi.mock('@/lib/api', () => ({
  api: {
    projects: vi.fn(),
    issues: vi.fn(),
    people: vi.fn(),
  },
}))

import { api } from '@/lib/api'

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <IssuesPage />
    </QueryClientProvider>,
  )
}

describe('IssuesPage filters', () => {
  beforeEach(() => {
    vi.mocked(api.projects).mockResolvedValue([])
    vi.mocked(api.issues).mockResolvedValue({ items: [], total: 0, page: 1, page_size: 25 })
    vi.mocked(api.people).mockResolvedValue([])
  })

  it('shows Clear all while default filters are on, then hides it after a click', async () => {
    renderPage()
    const clear = await screen.findByRole('button', { name: 'Clear all' })
    fireEvent.click(clear)
    expect(screen.queryByRole('button', { name: 'Clear all' })).not.toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Status' })).toHaveTextContent('All statuses')
    expect(screen.getByRole('combobox', { name: 'Environment' })).toHaveTextContent('All environments')
  })
})
