import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownView } from './MarkdownView'

describe('MarkdownView', () => {
  it('renders stored comment Markdown', () => {
    render(<MarkdownView value={'**retry** the [worker](https://example.com/worker)'} />)
    expect(screen.getByText('retry')).toHaveProperty('tagName', 'STRONG')
    expect(screen.getByRole('link', { name: 'worker' })).toHaveAttribute('href', 'https://example.com/worker')
  })

  it('does not keep a javascript link', () => {
    render(<MarkdownView value={'[bad](javascript:alert(1))'} />)
    expect(screen.queryByRole('link', { name: 'bad' })).toBeNull()
    expect(screen.getByText('bad')).toBeInTheDocument()
  })
})
