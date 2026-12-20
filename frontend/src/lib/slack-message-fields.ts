import type { Organisation } from '@/lib/api'

export type SlackMessageField = Organisation['slack_message_fields'][number]

export const slackMessageFieldOptions: { id: SlackMessageField; label: string }[] = [
  { id: 'title', label: 'Title' },
  { id: 'team', label: 'Team' },
  { id: 'service', label: 'Service' },
  { id: 'environment', label: 'Environment' },
  { id: 'release', label: 'Release' },
  { id: 'frame', label: 'First in-app frame' },
  { id: 'assignee', label: 'Assignee' },
  { id: 'count', label: 'Count' },
  { id: 'link', label: 'Link back to the issue' },
]

export const defaultSlackMessageFields: SlackMessageField[] = slackMessageFieldOptions.map((f) => f.id)

export function toggleSlackMessageField(
  fields: SlackMessageField[],
  id: SlackMessageField,
  on: boolean,
): SlackMessageField[] {
  const set = new Set(fields)
  if (on) set.add(id)
  else set.delete(id)
  return slackMessageFieldOptions.map((f) => f.id).filter((key) => set.has(key))
}
