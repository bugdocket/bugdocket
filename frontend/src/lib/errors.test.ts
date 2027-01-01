import { describe, expect, it } from 'vitest'
import { errorMessage, isNotFound, passwordError, PROJECT_KEY_MESSAGE, PROJECT_KEY_RE } from './errors'
import { detailStatus } from './detail'

describe('errors', () => {
  it('uses the API sentence, then the fallback', () => {
    expect(errorMessage(new Error('Enter a name.'), 'fallback')).toBe('Enter a name.')
    expect(errorMessage(new Error('  '), 'Could not load.')).toBe('Could not load.')
    expect(errorMessage('nope', 'Could not load.')).toBe('Could not load.')
  })

  it('treats only the API not-found sentence as missing', () => {
    expect(isNotFound(new Error('not found'))).toBe(true)
    expect(isNotFound(new Error('internal error'))).toBe(false)
  })

  it('checks password length in characters', () => {
    expect(passwordError('short')).toBe('Password must be at least 10 characters.')
    expect(passwordError('a'.repeat(73))).toBe('Password must be at most 72 characters.')
    expect(passwordError('password12')).toBe('')
  })

  it('accepts a project key in the documented shape', () => {
    expect(PROJECT_KEY_RE.test('APP')).toBe(true)
    expect(PROJECT_KEY_RE.test('APP-1')).toBe(false)
    expect(PROJECT_KEY_MESSAGE).toContain('Example: APP.')
  })
})

describe('detailStatus', () => {
  it('keeps 404 copy for a missing id and a load sentence for other failures', () => {
    expect(detailStatus({ isLoading: true, isError: false, error: null, data: undefined }, 'Rule not found.', 'Could not load this rule.')).toEqual({
      kind: 'loading',
      text: 'Loading…',
    })
    expect(
      detailStatus({ isLoading: false, isError: true, error: new Error('not found'), data: undefined }, 'Rule not found.', 'Could not load this rule.'),
    ).toEqual({ kind: 'missing', text: 'Rule not found.' })
    expect(
      detailStatus(
        { isLoading: false, isError: true, error: new Error('internal error'), data: undefined },
        'Rule not found.',
        'Could not load this rule.',
      ).text,
    ).toContain('Could not load this rule.')
  })
})
