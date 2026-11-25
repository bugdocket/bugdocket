import { ChevronDownIcon } from 'lucide-react'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

export type SelectOption = { value: string; label: string }

export const selectTriggerClass =
  'flex h-9 w-full items-center justify-between gap-2 rounded-md border border-input bg-card px-3 text-left text-sm outline-none ring-primary/30 focus-visible:ring-2'

function SelectTrigger({
  children,
  muted,
  className,
  'aria-label': ariaLabel,
}: {
  children: string
  muted?: boolean
  className?: string
  'aria-label'?: string
}) {
  return (
    <DropdownMenuTrigger type="button" aria-label={ariaLabel} className={cn(selectTriggerClass, className)}>
      <span className={cn('min-w-0 truncate', muted && 'text-muted-foreground')}>{children}</span>
      <ChevronDownIcon className="size-4 shrink-0 opacity-70" />
    </DropdownMenuTrigger>
  )
}

export function MultiSelect({
  options,
  value,
  onChange,
  placeholder = 'Select',
  className,
  'aria-label': ariaLabel,
}: {
  options: SelectOption[]
  value: string[]
  onChange: (next: string[]) => void
  placeholder?: string
  className?: string
  'aria-label'?: string
}) {
  const selected = value.length
  const labels = options.filter((o) => value.includes(o.value)).map((o) => o.label)
  const triggerText = selected === 0 ? placeholder : selected === 1 ? labels[0] : `${selected} selected`

  function toggle(id: string) {
    onChange(value.includes(id) ? value.filter((x) => x !== id) : [...value, id])
  }

  return (
    <DropdownMenu modal={false}>
      <SelectTrigger muted={selected === 0} className={className} aria-label={ariaLabel}>
        {triggerText}
      </SelectTrigger>
      <DropdownMenuContent align="start" className="z-[60]">
        {options.length === 0 ? (
          <p className="px-1.5 py-1 text-sm text-muted-foreground">None yet</p>
        ) : (
          options.map((opt) => (
            <DropdownMenuCheckboxItem
              key={opt.value}
              checked={value.includes(opt.value)}
              onCheckedChange={() => toggle(opt.value)}
              onSelect={(e) => e.preventDefault()}
            >
              {opt.label}
            </DropdownMenuCheckboxItem>
          ))
        )}
        {selected > 0 ? (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem className="text-muted-foreground" onSelect={() => onChange([])}>
              Clear selection
            </DropdownMenuItem>
          </>
        ) : null}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
