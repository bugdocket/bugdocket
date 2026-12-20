import { describe, expect, it } from 'vitest'
import { allowedMarkdownHref } from './markdown'

describe('allowedMarkdownHref', () => {
  it('allows http, https, and mailto', () => {
    expect(allowedMarkdownHref('https://example.com')).toBe(true)
    expect(allowedMarkdownHref('http://example.com')).toBe(true)
    expect(allowedMarkdownHref('mailto:ops@example.com')).toBe(true)
  })

  it('rejects other schemes and junk', () => {
    expect(allowedMarkdownHref('javascript:alert(1)')).toBe(false)
    expect(allowedMarkdownHref('/issues/APP-1')).toBe(false)
    expect(allowedMarkdownHref('not a url')).toBe(false)
  })
})
