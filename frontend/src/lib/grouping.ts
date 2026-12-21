import type { GroupingInfo, Issue, IssueEventDetail } from '@/lib/api'

export const groupingAlgorithm =
  'SDK fingerprint, then the first matching fingerprint rule, then exception type + culprit + rewritten message'

export function normaliseMessage(s: string) {
  return s
    .replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi, '<uuid>')
    .replace(/\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?/g, '<date>')
    .replace(/\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b/gi, '<email>')
    .replace(/\bhttps?:\/\/[^\s]+/gi, '<url>')
    .replace(/(?:[0-9a-f]{0,4}:){2,7}[0-9a-f]{0,4}/gi, '<ip>')
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, '<ip>')
    .replace(/\b[0-9a-f]{64}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{40}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{32}\b/gi, '<hash>')
    .replace(/\b[0-9a-f]{8,}\b/gi, '<hex>')
    .replace(/\b([A-Za-z_][\w]*)=(?:'[^']*'|"[^"]*")/g, '$1=<str>')
    .replace(/\b\d+(?:\.\d+)?(?:ns|us|µs|ms|s|m|h)\b/g, '<duration>')
    .replace(/\b\d+\.\d+\b/g, '<num>')
    .replace(/\b\d+\b/g, '<num>')
    .trim()
}

export function groupingFrom(issue: Issue, event?: IssueEventDetail | null): GroupingInfo {
  let exceptionType = issue.exception_type ?? ''
  let culprit = issue.culprit ?? ''
  let message = ''
  if (event) {
    if (!exceptionType && event.exceptions?.length) {
      exceptionType = event.exceptions[event.exceptions.length - 1]?.type ?? ''
    }
    if (!culprit) {
      culprit = event.culprit ?? ''
    }
    message = event.message ?? ''
  }
  const normalised = normaliseMessage(message)
  return {
    fingerprint: issue.fingerprint,
    exception_type: exceptionType,
    culprit,
    message,
    normalised_message: normalised,
    rewrite_message: normalised,
    algorithm: groupingAlgorithm,
    source: 'default',
    matched_rule: '',
    sdk_fingerprint: [],
  }
}
