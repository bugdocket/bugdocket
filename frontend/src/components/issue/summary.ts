export function seenCountLabel(count: number) {
  return count === 1 ? 'Seen 1 time' : `Seen ${count} times`
}

export function seenReleaseSuffix(
  count: number,
  countInRelease: number,
  lastRelease: string | null | undefined,
  hasSpreads: boolean,
) {
  if (!lastRelease) return ''
  const qty = count === countInRelease ? '' : `${countInRelease} `
  const phrase = `${qty}in ${lastRelease}`
  if (!hasSpreads && count === countInRelease) return ` ${phrase}`
  return ` · ${phrase}`
}

export function shortCulprit(culprit: string) {
  const inAt = culprit.lastIndexOf(' in ')
  const path = inAt === -1 ? culprit : culprit.slice(0, inAt)
  const suffix = inAt === -1 ? '' : culprit.slice(inAt)
  const slash = Math.max(path.lastIndexOf('/'), path.lastIndexOf('\\'))
  const file = slash === -1 ? path : path.slice(slash + 1)
  const display = `${file}${suffix}`
  return { display, full: culprit, shortened: display !== culprit }
}
