export type MuteChoice = '1h' | '4h' | '1d' | '1w' | 'forever' | 'custom'
export type MuteUnit = 'hours' | 'days' | 'weeks'

export const muteChoices: { id: MuteChoice; label: string }[] = [
  { id: '1h', label: '1 hour' },
  { id: '4h', label: '4 hours' },
  { id: '1d', label: '1 day' },
  { id: '1w', label: '1 week' },
  { id: 'forever', label: 'Forever' },
  { id: 'custom', label: 'Custom' },
]

const presetMs: Record<Exclude<MuteChoice, 'forever' | 'custom'>, number> = {
  '1h': 60 * 60 * 1000,
  '4h': 4 * 60 * 60 * 1000,
  '1d': 24 * 60 * 60 * 1000,
  '1w': 7 * 24 * 60 * 60 * 1000,
}

const unitMs: Record<MuteUnit, number> = {
  hours: 60 * 60 * 1000,
  days: 24 * 60 * 60 * 1000,
  weeks: 7 * 24 * 60 * 60 * 1000,
}

export function mutedUntilISO(
  choice: MuteChoice,
  customAmount: number,
  customUnit: MuteUnit,
  now = Date.now(),
): string | null {
  if (choice === 'forever') return null
  const ms =
    choice === 'custom' ? Math.floor(customAmount) * unitMs[customUnit] : presetMs[choice]
  if (!Number.isFinite(ms) || ms < 1) return null
  return new Date(now + ms).toISOString()
}
