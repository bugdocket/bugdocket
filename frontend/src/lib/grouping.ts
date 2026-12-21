export const groupingAlgorithm =
  'SDK fingerprint, then the first matching fingerprint rule, then exception type + culprit + rewritten message'

export function normaliseMessage(s: string) {
  return s
    .replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi, '<uuid>')
    .replace(/\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?/g, '<date>')
    .replace(/\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b/gi, '<email>')
    .replace(/\bhttps?:\/\/[^\s]+/gi, '<url>')
    .replace(/(?:[0-9a-f]{0,4}:){2,7}[0-9a-f]{0,4}/gi, (match, offset, whole) =>
      replaceIPv6(match, offset, whole),
    )
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, '<ip>')
    .replace(/\b[0-9a-f]{64}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{40}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{32}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{8,}\b/gi, (match) => (/[a-f]/i.test(match) ? '<hex>' : match))
    .replace(/\b([A-Za-z_][\w]*)=(?:'[^']*'|"[^"]*")/g, '$1=<str>')
    .replace(/\b\d+(?:\.\d+)?(?:ns|us|µs|ms|s|m|h)\b/g, '<duration>')
    .replace(/\b\d+\.\d+\b/g, '<num>')
    .replace(/\b\d+\b/g, '<num>')
    .trim()
}

function replaceIPv6(match: string, offset: number, whole: string) {
  const before = offset > 0 ? whole[offset - 1] : ''
  const after = offset + match.length < whole.length ? whole[offset + match.length] : ''
  if (isIPv6TokenChar(before) || isIPv6TokenChar(after) || !isIPv6(match)) {
    return match
  }
  return '<ip>'
}

function isIPv6TokenChar(c: string) {
  return c !== '' && /[0-9A-Za-z:.]/.test(c)
}

function isIPv6(token: string) {
  try {
    const host = new URL(`http://[${token}]`).hostname
    return host.includes(':')
  } catch {
    return false
  }
}
