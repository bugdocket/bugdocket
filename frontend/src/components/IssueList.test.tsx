import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Issue } from '@/lib/api'
import { TooltipProvider } from '@/components/ui/tooltip'
import { IssueList, pageWindow, projectKeyFromPath } from './IssueList'

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => () => {},
  useRouterState: ({ select }: { select: (s: { location: { pathname: string } }) => unknown }) =>
    select({ location: { pathname: '/issues' } }),
}))

vi.mock('@/components/IssueInspector', () => ({
  IssueInspector: () => <aside>inspector</aside>,
}))

vi.mock('@/hooks/use-mobile', () => ({
  useIsMobile: () => false,
}))

function issue(n: number): Issue {
  return {
    id: `i${n}`,
    public_id: `APP-${n}`,
    status: 'open',
    title: `boom ${n}`,
    count: 1,
    count_in_current_release: 1,
    first_seen: '2026-01-01T00:00:00Z',
    last_seen: '2026-01-01T00:00:00Z',
    environments: ['production'],
    handled: false,
    fingerprint: `fp${n}`,
  }
}

function renderList(over: {
  issues?: Issue[]
  total?: number
  page?: number
  onPageChange?: (page: number) => void
} = {}) {
  const onPageChange = over.onPageChange ?? vi.fn()
  render(
    <TooltipProvider>
      <IssueList
        issues={over.issues ?? [issue(1)]}
        total={over.total ?? over.issues?.length ?? 1}
        page={over.page ?? 1}
        pageSize={25}
        onPageChange={onPageChange}
        empty="none"
      />
    </TooltipProvider>,
  )
  return onPageChange
}

afterEach(cleanup)

describe('projectKeyFromPath', () => {
  it('reads the project key from a project issues URL', () => {
    expect(projectKeyFromPath('/projects/PRD')).toBe('PRD')
  })

  it('ignores other project and issues URLs', () => {
    expect(projectKeyFromPath('/projects')).toBeUndefined()
    expect(projectKeyFromPath('/projects/PRD/detail')).toBeUndefined()
    expect(projectKeyFromPath('/issues')).toBeUndefined()
    expect(projectKeyFromPath('/issues/PRD-1')).toBeUndefined()
  })
})

describe('pageWindow', () => {
  it('lists every page when there are few', () => {
    expect(pageWindow(1, 3)).toEqual([1, 2, 3])
  })

  it('keeps first, last, and neighbours with ellipsis', () => {
    expect(pageWindow(5, 12)).toEqual([1, 'ellipsis', 4, 5, 6, 'ellipsis', 12])
  })
})

describe('IssueList pagination', () => {
  it('shows the count and page buttons', () => {
    renderList({ issues: Array.from({ length: 25 }, (_, i) => issue(i + 1)), total: 30, page: 1 })
    expect(screen.getByText('1–25 of 30')).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'pagination' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Go to previous page' })).toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByRole('link', { name: 'Go to next page' })).not.toHaveAttribute('aria-disabled', 'true')
  })

  it('asks for the next page', () => {
    const onPageChange = renderList({
      issues: Array.from({ length: 25 }, (_, i) => issue(i + 1)),
      total: 30,
      page: 1,
    })
    fireEvent.click(screen.getByRole('link', { name: 'Go to next page' }))
    expect(onPageChange).toHaveBeenCalledWith(2)
  })

  it('shows the last page count', () => {
    renderList({ issues: Array.from({ length: 5 }, (_, i) => issue(i + 26)), total: 30, page: 2 })
    expect(screen.getByText('26–30 of 30')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Go to next page' })).toHaveAttribute('aria-disabled', 'true')
  })
})
