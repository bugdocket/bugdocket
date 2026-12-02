import { X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export function IssueSearchField({
  value,
  onChange,
  label = 'Search issues',
  placeholder = 'Search ID or title',
}: {
  value: string
  onChange: (value: string) => void
  label?: string
  placeholder?: string
}) {
  return (
    <div className="relative">
      <Input
        aria-label={label}
        className="h-8 w-56 rounded-lg pr-8"
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      {value ? (
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          className="absolute top-1/2 right-0.5 -translate-y-1/2 text-muted-foreground"
          aria-label="Clear search"
          onClick={() => onChange('')}
        >
          <X />
        </Button>
      ) : null}
    </div>
  )
}
