import {
  slackMessageFieldOptions,
  toggleSlackMessageField,
  type SlackMessageField,
} from '@/lib/slack-message-fields'

export function SlackMessageFields({
  value,
  onChange,
  disabled,
}: {
  value: SlackMessageField[]
  onChange: (fields: SlackMessageField[]) => void
  disabled?: boolean
}) {
  return (
    <div className="grid gap-2">
      {slackMessageFieldOptions.map((field) => (
        <label key={field.id} className="flex items-start gap-2 text-sm">
          <input
            type="checkbox"
            className="mt-0.5 size-4"
            checked={value.includes(field.id)}
            disabled={disabled}
            onChange={(e) => onChange(toggleSlackMessageField(value, field.id, e.target.checked))}
          />
          <span>{field.label}</span>
        </label>
      ))}
    </div>
  )
}
