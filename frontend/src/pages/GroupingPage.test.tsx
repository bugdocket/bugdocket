import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GroupingFingerprintRule, GroupingRewriteRule } from '@/lib/api'
import { GroupingPage } from './GroupingPage'
import { RewriteRuleNewPage } from './RewriteRuleNewPage'
import { RewriteRuleDetailPage } from './RewriteRuleDetailPage'
import { FingerprintRuleNewPage } from './FingerprintRuleNewPage'
import { FingerprintRuleDetailPage } from './FingerprintRuleDetailPage'

const navigate = vi.fn()

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={String(to ?? '#')}>{children}</a>,
}))

vi.mock('@/lib/api', () => ({
  api: {
    groupingRewriteRules: vi.fn(),
    groupingFingerprintRules: vi.fn(),
    groupingRewriteRule: vi.fn(),
    previewGroupingRewrite: vi.fn(),
    reorderGroupingRewriteRules: vi.fn(),
    reorderGroupingFingerprintRules: vi.fn(),
    deleteGroupingRewriteRule: vi.fn(),
    deleteGroupingFingerprintRule: vi.fn(),
    createGroupingRewriteRule: vi.fn(),
    updateGroupingRewriteRule: vi.fn(),
    groupingFingerprintRule: vi.fn(),
    createGroupingFingerprintRule: vi.fn(),
    updateGroupingFingerprintRule: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const rewrite: GroupingRewriteRule = {
  id: 'rw1',
  name: 'booking ids',
  position: 0,
  enabled: true,
  pattern: 'booking <hex>',
  replacement: 'booking',
}

const fingerprint: GroupingFingerprintRule = {
  id: 'fp1',
  name: 'db down',
  position: 0,
  enabled: true,
  conditions: { all: [{ field: 'exception_type', value: 'OperationalError' }] },
  fingerprint: ['db-down'],
  title: 'Database down',
}

function wrap(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return <QueryClientProvider client={client}>{ui}</QueryClientProvider>
}

describe('GroupingPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.groupingRewriteRules).mockResolvedValue([rewrite])
    vi.mocked(api.groupingFingerprintRules).mockResolvedValue([fingerprint])
    vi.mocked(api.previewGroupingRewrite).mockResolvedValue({
      normalised_message: 'booking <hex>',
      rewrite_message: 'booking',
    })
    vi.mocked(api.reorderGroupingRewriteRules).mockResolvedValue({ ok: true })
  })

  it('lists rewrite and fingerprint rules and previews a message', async () => {
    render(wrap(<GroupingPage />))
    expect(await screen.findByRole('button', { name: 'booking ids' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'db down' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Preview message'), { target: { value: 'booking deadbeef' } })
    fireEvent.click(screen.getByRole('button', { name: 'Preview' }))
    expect(await screen.findByText('booking <hex>')).toBeInTheDocument()
    expect(screen.getByText('booking')).toBeInTheDocument()
  })

  it('reorders rewrite rules', async () => {
    vi.mocked(api.groupingRewriteRules).mockResolvedValue([
      rewrite,
      { ...rewrite, id: 'rw2', name: 'user ids', position: 1 },
    ])
    render(wrap(<GroupingPage />))
    fireEvent.click(await screen.findByRole('button', { name: 'Move user ids up' }))
    await waitFor(() => expect(api.reorderGroupingRewriteRules).toHaveBeenCalledWith(['rw2', 'rw1']))
  })
})

describe('RewriteRuleNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
  })

  it('says the pattern runs after normalisation', () => {
    render(wrap(<RewriteRuleNewPage />))
    expect(screen.getByPlaceholderText('booking <hex>')).toBeInTheDocument()
    expect(screen.getByText(/after built-in normalisation/)).toBeInTheDocument()
  })

  it('cancels back to the grouping list', () => {
    render(wrap(<RewriteRuleNewPage />))
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/grouping' })
    expect(api.createGroupingRewriteRule).not.toHaveBeenCalled()
  })

  it('shows an invalid regex error', async () => {
    vi.mocked(api.createGroupingRewriteRule).mockRejectedValue(new Error('invalid regex'))
    render(wrap(<RewriteRuleNewPage />))
    const inputs = screen.getAllByRole('textbox')
    fireEvent.change(inputs[0], { target: { value: 'bad' } })
    fireEvent.change(inputs[1], { target: { value: '(' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(await screen.findByText('invalid regex')).toBeInTheDocument()
  })
})

describe('RewriteRuleDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.groupingRewriteRule).mockResolvedValue(rewrite)
    vi.mocked(api.updateGroupingRewriteRule).mockResolvedValue(rewrite)
  })

  it('disables a rewrite rule', async () => {
    render(wrap(<RewriteRuleDetailPage id="rw1" />))
    expect(await screen.findByDisplayValue('booking ids')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(api.updateGroupingRewriteRule).toHaveBeenCalled())
  })

  it('shows a load failure separately from not found', async () => {
    vi.mocked(api.groupingRewriteRule).mockRejectedValue(new Error('internal error'))
    render(wrap(<RewriteRuleDetailPage id="rw1" />))
    expect(await screen.findByText(/Could not load this rule/)).toBeInTheDocument()
  })

  it('keeps the not-found copy for a missing rewrite rule', async () => {
    vi.mocked(api.groupingRewriteRule).mockRejectedValue(new Error('not found'))
    render(wrap(<RewriteRuleDetailPage id="missing" />))
    expect(await screen.findByText('Rule not found.')).toBeInTheDocument()
  })
})

describe('FingerprintRuleNewPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
  })

  it('says message globs see the raw message', () => {
    render(wrap(<FingerprintRuleNewPage />))
    expect(screen.getByText(/original message, not the normalised form/)).toBeInTheDocument()
  })

  it('cancels back to the grouping list', () => {
    render(wrap(<FingerprintRuleNewPage />))
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/grouping' })
    expect(api.createGroupingFingerprintRule).not.toHaveBeenCalled()
  })

  it('creates a fingerprint rule', async () => {
    vi.mocked(api.createGroupingFingerprintRule).mockResolvedValue(fingerprint)
    render(wrap(<FingerprintRuleNewPage />))
    const inputs = screen.getAllByRole('textbox')
    fireEvent.change(inputs[0], { target: { value: 'db down' } })
    fireEvent.change(screen.getByPlaceholderText('glob'), { target: { value: 'OperationalError' } })
    fireEvent.change(screen.getByPlaceholderText('db-down or {{ default }}, {{ tags.region }}'), {
      target: { value: 'db-down' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    await waitFor(() =>
      expect(api.createGroupingFingerprintRule).toHaveBeenCalledWith({
        name: 'db down',
        enabled: true,
        conditions: { all: [{ field: 'exception_type', value: 'OperationalError' }] },
        fingerprint: ['db-down'],
        title: '',
      }),
    )
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/grouping/fingerprint/$id', params: { id: 'fp1' } })
  })
})

describe('FingerprintRuleDetailPage', () => {
  afterEach(cleanup)

  beforeEach(() => {
    navigate.mockReset()
    vi.mocked(api.groupingFingerprintRule).mockResolvedValue(fingerprint)
    vi.mocked(api.updateGroupingFingerprintRule).mockResolvedValue(fingerprint)
  })

  it('saves a fingerprint rule and returns to the list', async () => {
    render(wrap(<FingerprintRuleDetailPage id="fp1" />))
    expect(await screen.findByDisplayValue('db down')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(api.updateGroupingFingerprintRule).toHaveBeenCalled())
    expect(navigate).toHaveBeenCalledWith({ to: '/settings/grouping' })
  })

  it('shows a load failure separately from not found', async () => {
    vi.mocked(api.groupingFingerprintRule).mockRejectedValue(new Error('internal error'))
    render(wrap(<FingerprintRuleDetailPage id="fp1" />))
    expect(await screen.findByText(/Could not load this rule/)).toBeInTheDocument()
  })

  it('keeps the not-found copy for a missing fingerprint rule', async () => {
    vi.mocked(api.groupingFingerprintRule).mockRejectedValue(new Error('not found'))
    render(wrap(<FingerprintRuleDetailPage id="missing" />))
    expect(await screen.findByText('Rule not found.')).toBeInTheDocument()
  })
})
