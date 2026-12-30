import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent, { PointerEventsCheckLevel } from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Issue } from '@/lib/api'
import { LinearIssueDialog } from './LinearIssueDialog'

vi.mock('@/lib/api', () => ({
  api: {
    issueLinear: vi.fn(),
    createLinearIssue: vi.fn(),
    updateProject: vi.fn(),
  },
}))

import { api } from '@/lib/api'

const issue: Issue = {
  id: 'i1',
  public_id: 'APP-1',
  status: 'open',
  title: 'Cannot read properties of undefined',
  count: 14,
  count_in_current_release: 14,
  first_seen: '2026-01-01T00:00:00Z',
  last_seen: '2026-01-01T00:00:00Z',
  environments: ['production'],
  handled: false,
  fingerprint: 'fp',
  linear_file: 'ready',
  project_name: 'Payments',
}

const draft = {
  can_create: true,
  team: { id: 'eng', name: 'Engineering' },
  projects: [
    { id: 'checkout', name: 'Checkout' },
    { id: 'billing', name: 'Billing' },
  ],
  mapped_project_id: 'checkout',
  title: 'APP-1 Cannot read properties of undefined',
  description_markdown:
    '[APP-1](http://localhost/issues/APP-1)\n\n**Project:** Payments\n**Environment:** production\n**Release:** 1.4.2\n**Seen:** 14 times\n**Culprit:** app/checkout.ts',
  priority_label: 'No priority',
  status_label: "The Linear team's default status",
}

function renderDialog() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={client}>
      <LinearIssueDialog issue={issue} open onOpenChange={() => {}} />
    </QueryClientProvider>,
  )
}

afterEach(cleanup)

describe('LinearIssueDialog', () => {
  beforeEach(() => {
    HTMLElement.prototype.scrollIntoView = vi.fn()
    vi.mocked(api.issueLinear).mockResolvedValue(draft)
    vi.mocked(api.createLinearIssue).mockResolvedValue({ ...issue, linear_issue_url: 'https://linear.app/acme/issue/APP-1/boom' })
  })

  it('prefills the title, description, and read-only Linear defaults', async () => {
    renderDialog()
    expect(await screen.findByDisplayValue('APP-1 Cannot read properties of undefined')).toBeInTheDocument()
    const box = screen.getByRole('textbox', { name: 'Description' })
    expect(box).toHaveTextContent('APP-1')
    expect(box).toHaveTextContent('Project: Payments')
    expect(box).toHaveTextContent('Environment: production')
    expect(box).toHaveTextContent('Release: 1.4.2')
    expect(box).toHaveTextContent('Seen: 14 times')
    expect(box).toHaveTextContent('Culprit: app/checkout.ts')
    expect(screen.getByText('Engineering')).toBeInTheDocument()
    expect(screen.getByText('No priority')).toBeInTheDocument()
    expect(screen.getByText("The Linear team's default status")).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Linear project' })).toHaveTextContent('Checkout')
    expect(screen.getByText(/After filing, owner and done stay in sync/)).toBeInTheDocument()
    expect(screen.getByText(/People match by email/)).toBeInTheDocument()
  })

  it('files the chosen project without updating the saved mapping', async () => {
    renderDialog()
    await screen.findByDisplayValue('APP-1 Cannot read properties of undefined')
    const user = userEvent.setup({ pointerEventsCheck: PointerEventsCheckLevel.Never })
    await user.click(screen.getByRole('combobox', { name: 'Linear project' }))
    await user.click(await screen.findByRole('option', { name: 'Billing' }))
    fireEvent.change(screen.getByDisplayValue('APP-1 Cannot read properties of undefined'), {
      target: { value: 'APP-1 edited title' },
    })
    await userEvent.click(screen.getByRole('button', { name: 'Create issue' }))
    expect(api.createLinearIssue).toHaveBeenCalledWith('APP-1', {
      title: 'APP-1 edited title',
      description: expect.stringContaining('**Project:** Payments'),
      linear_project_id: 'billing',
    })
    expect(api.updateProject).not.toHaveBeenCalled()
  })

  it('leaves the project blank when the saved mapping is stale', async () => {
    vi.mocked(api.issueLinear).mockResolvedValue({
      ...draft,
      can_create: false,
      mapped_project_id: null,
      reason: 'The saved Linear project is not on Engineering.',
    })
    renderDialog()
    expect(await screen.findByRole('combobox', { name: 'Linear project' })).toHaveTextContent('Select a project')
    expect(screen.getByText(/not on Engineering/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Create issue' })).toBeDisabled()
  })
})
