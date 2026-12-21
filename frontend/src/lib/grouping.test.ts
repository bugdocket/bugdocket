import { describe, expect, it } from 'vitest'
import { normaliseMessage } from './grouping'

describe('normaliseMessage', () => {
  it('replaces numbers, UUIDs, and dates', () => {
    expect(
      normaliseMessage('user 123 had 550e8400-e29b-41d4-a716-446655440000 at 2026-01-02T09:12:00Z'),
    ).toBe('user <num> had <uuid> at <date>')
  })

  it('leaves plain text', () => {
    expect(normaliseMessage('plain')).toBe('plain')
  })

  it('replaces a trailing number', () => {
    expect(normaliseMessage('id=99')).toBe('id=<num>')
  })

  it('replaces hashes, addresses, durations, and quoted values', () => {
    expect(normaliseMessage('could not connect to 192.0.2.10:5432 after 123ms')).toBe(
      'could not connect to <ip>:<num> after <duration>',
    )
    expect(normaliseMessage('missing /tmp/67eed793eee14712a1fdd90b8f0497bf')).toBe('missing /tmp/<hash>')
    expect(normaliseMessage("name='alice'")).toBe('name=<str>')
  })

  it('keeps clocks, C++ identifiers, and long decimal ids', () => {
    expect(normaliseMessage('failed at 09:12:00')).toBe('failed at <num>:<num>:<num>')
    expect(normaliseMessage('std::string failed')).toBe('std::string failed')
    expect(normaliseMessage('foo::bar')).toBe('foo::bar')
    expect(normaliseMessage('user id 12345678 failed')).toBe('user id <num> failed')
    expect(normaliseMessage('loopback ::1 refused')).toBe('loopback <ip> refused')
  })
})
