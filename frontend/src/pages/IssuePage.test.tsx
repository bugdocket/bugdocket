import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { IssuesBackLink } from './IssuePage'

vi.mock('@tanstack/react-router', () => ({
  Link: ({
    children,
    to,
    params,
  }: {
    children?: ReactNode
    to?: string
    params?: { key?: string }
  }) => <a href={params?.key ? `/projects/${params.key}` : String(to ?? '#')}>{children}</a>,
}))

describe('IssuesBackLink', () => {
  afterEach(cleanup)

  it('returns to the project issues list when opened from a project', () => {
    render(<IssuesBackLink from="PRD" />)
    expect(screen.getByRole('link', { name: '← Issues' })).toHaveAttribute('href', '/projects/PRD')
  })

  it('returns to the global issues list otherwise', () => {
    render(<IssuesBackLink />)
    expect(screen.getByRole('link', { name: '← Issues' })).toHaveAttribute('href', '/issues')
  })
})
