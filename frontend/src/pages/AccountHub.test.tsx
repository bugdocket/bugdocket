import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { AccountHub } from './AccountHub'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

describe('AccountHub', () => {
  it('lists profile, appearance, and API tokens as cards', () => {
    render(<AccountHub />)
    expect(screen.getByRole('heading', { name: 'Account' })).toBeInTheDocument()
    expect(screen.queryByRole('tab')).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: /^Profile/ })).toHaveAttribute('href', '/account/profile')
    expect(screen.getByRole('link', { name: /^Appearance/ })).toHaveAttribute('href', '/account/appearance')
    expect(screen.getByRole('link', { name: /^API tokens/ })).toHaveAttribute('href', '/account/tokens')
  })
})
