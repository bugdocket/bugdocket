import { Eye, EyeOff } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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

export function SlackChannelInput({
  value,
  onChange,
  placeholder,
  disabled,
  channels,
  listId,
}: {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  disabled?: boolean
  channels: { id: string; name: string }[]
  listId: string
}) {
  return (
    <>
      <Input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        disabled={disabled}
        autoComplete="off"
        list={channels.length ? listId : undefined}
      />
      {channels.length ? (
        <datalist id={listId}>
          {channels.map((ch) => (
            <option key={ch.id} value={`#${ch.name}`} />
          ))}
        </datalist>
      ) : null}
    </>
  )
}

export function SecretInput({
  value,
  onChange,
  placeholder,
  secret,
}: {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  secret: string
}) {
  const [visible, setVisible] = useState(false)
  return (
    <div className="relative">
      <Input
        type={visible ? 'text' : 'password'}
        autoComplete="off"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="pr-9"
      />
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        className="absolute top-1/2 right-0.5 -translate-y-1/2 text-muted-foreground"
        aria-label={visible ? `Hide ${secret}` : `Show ${secret}`}
        aria-pressed={visible}
        onClick={() => setVisible((v) => !v)}
      >
        {visible ? <EyeOff /> : <Eye />}
      </Button>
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
  options: { value: string; label: string; content?: ReactNode }[]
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
      <SelectContent position="popper" align="start" className="z-[60]">
        {options.map((o) => (
          <SelectItem
            key={o.value === '' ? none : o.value}
            value={o.value === '' ? none : o.value}
            aria-label={o.label}
          >
            {o.content ?? o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
