import { describe, expect, it } from 'vitest'
import { seenCountLabel, seenReleaseSuffix, shortCulprit } from './summary'

describe('seenCountLabel', () => {
  it('uses singular for one event', () => {
    expect(seenCountLabel(1)).toBe('Seen 1 time')
  })

  it('uses plural otherwise', () => {
    expect(seenCountLabel(284)).toBe('Seen 284 times')
  })
})

describe('seenReleaseSuffix', () => {
  it('omits a missing release', () => {
    expect(seenReleaseSuffix(1, 1, null, false)).toBe('')
  })

  it('folds matching counts into the seen phrase', () => {
    expect(seenReleaseSuffix(1, 1, 'my-project-name@2.3.12', false)).toBe(' in my-project-name@2.3.12')
  })

  it('keeps a separator when spreads sit between count and release', () => {
    expect(seenReleaseSuffix(284, 284, '1.4.0', true)).toBe(' · in 1.4.0')
  })

  it('shows the current-release count when it differs', () => {
    expect(seenReleaseSuffix(284, 12, '1.4.0', false)).toBe(' · 12 in 1.4.0')
  })
})

describe('shortCulprit', () => {
  it('keeps a short filename culprit', () => {
    expect(shortCulprit('app.py in foo')).toEqual({
      display: 'app.py in foo',
      full: 'app.py in foo',
      shortened: false,
    })
  })

  it('keeps the function and drops path prefixes', () => {
    const full = 'file:///home/klaas/dev/mksourcemaps/bundled.min.js in bar'
    expect(shortCulprit(full)).toEqual({
      display: 'bundled.min.js in bar',
      full,
      shortened: true,
    })
  })

  it('shortens windows paths', () => {
    expect(shortCulprit('C:\\src\\app\\main.js in init').display).toBe('main.js in init')
  })
})
