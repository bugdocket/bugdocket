import type { ReactNode } from 'react'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { cn } from '@/lib/utils'

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid gap-1.5">
      <Label>{label}</Label>
      {children}
    </div>
  )
}

const none = '__none__'

export function SelectBox({
  value,
  onValueChange,
  options,
  placeholder,
  className,
  'aria-label': ariaLabel,
  disabled,
}: {
  value: string
  onValueChange: (value: string) => void
  options: { value: string; label: string }[]
  placeholder?: string
  className?: string
  'aria-label'?: string
  disabled?: boolean
}) {
  return (
    <Select value={value === '' ? none : value} onValueChange={(v) => onValueChange(v === none ? '' : v)} disabled={disabled}>
      <SelectTrigger aria-label={ariaLabel} size="default" className={cn('w-full bg-card', className)}>
        <SelectValue placeholder={placeholder} />
      </SelectTrigger>
      <SelectContent position="popper" align="start">
        {options.map((o) => (
          <SelectItem key={o.value === '' ? none : o.value} value={o.value === '' ? none : o.value}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
