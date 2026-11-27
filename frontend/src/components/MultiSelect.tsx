import { ChevronDownIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

export type SelectOption = { value: string; label: string; content?: ReactNode }

export const selectTriggerClass =
  'flex h-8 w-full items-center justify-between gap-1.5 rounded-lg border border-input bg-card py-2 pr-2 pl-2.5 text-left text-sm whitespace-nowrap outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50'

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
      <ChevronDownIcon className="size-4 shrink-0 text-muted-foreground" />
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
      <DropdownMenuContent align="start" className="z-[60] w-max min-w-(--radix-dropdown-menu-trigger-width)">
        {options.length === 0 ? (
          <p className="px-1.5 py-1 text-sm text-muted-foreground">None yet</p>
        ) : (
          options.map((opt) => (
            <DropdownMenuCheckboxItem
              key={opt.value}
              aria-label={opt.label}
              checked={value.includes(opt.value)}
              onCheckedChange={() => toggle(opt.value)}
              onSelect={(e) => e.preventDefault()}
            >
              {opt.content ?? opt.label}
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
