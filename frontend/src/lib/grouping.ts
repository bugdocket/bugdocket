import type { GroupingInfo, Issue, IssueEventDetail } from '@/lib/api'

export const groupingAlgorithm =
  'exception type + culprit + message; numbers, UUIDs, and dates in the message become placeholders before hashing'

export function normaliseMessage(s: string) {
  return s
    .replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi, '<uuid>')
    .replace(/\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?/g, '<date>')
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
  return {
    fingerprint: issue.fingerprint,
    exception_type: exceptionType,
    culprit,
    message,
    normalised_message: normaliseMessage(message),
    algorithm: groupingAlgorithm,
  }
}
