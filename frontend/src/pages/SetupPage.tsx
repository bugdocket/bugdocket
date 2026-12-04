import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState, type ReactNode } from 'react'
import { BrandMark } from '@/components/BrandMark'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'

export function SetupPage() {
  const navigate = useNavigate()
  const [form, setForm] = useState({
    name: '',
    password: '',
    confirm: '',
    org_name: 'My team',
    team_name: 'Engineering',
    project_name: 'App',
    project_key: 'APP',
  })
  const setup = useMutation({
    mutationFn: () => {
      if (form.password !== form.confirm) {
        return Promise.reject(new Error('Passwords do not match'))
      }
      return api.setup({
        name: form.name,
        password: form.password,
        org_name: form.org_name,
        team_name: form.team_name,
        project_name: form.project_name,
        project_key: form.project_key,
      })
    },
    onSuccess: () => navigate({ to: '/issues' }),
  })

  function set<K extends keyof typeof form>(k: K, v: string) {
    setForm((f) => ({ ...f, [k]: v }))
  }

  return (
    <div className="mx-auto flex min-h-screen max-w-lg flex-col justify-center px-4">
      <div className="mb-2 flex items-center justify-center gap-1.5 text-primary dark:text-foreground">
        <BrandMark tone="page" />
        <h1 className="text-[22px] leading-7 font-semibold tracking-tight">bugdocket</h1>
      </div>
      <p className="mb-6 text-center text-sm text-muted-foreground">
        Your name and a new password, then the first team and project.
      </p>
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            setup.mutate()
          }}
        >
          <Field label="Name">
            <Input required value={form.name} onChange={(e) => set('name', e.target.value)} autoComplete="name" />
          </Field>
          <Field label="New password">
            <Input type="password" required minLength={10} value={form.password} onChange={(e) => set('password', e.target.value)} autoComplete="new-password" />
          </Field>
          <Field label="Confirm password">
            <Input type="password" required minLength={10} value={form.confirm} onChange={(e) => set('confirm', e.target.value)} autoComplete="new-password" />
          </Field>
          <Field label="Organisation">
            <Input required value={form.org_name} onChange={(e) => set('org_name', e.target.value)} />
          </Field>
          <Field label="First team">
            <Input required value={form.team_name} onChange={(e) => set('team_name', e.target.value)} />
          </Field>
          <Field label="First project">
            <Input required value={form.project_name} onChange={(e) => set('project_name', e.target.value)} />
          </Field>
          <Field label="Project key (Linear-style)">
            <Input
              required
              value={form.project_key}
              onChange={(e) => set('project_key', e.target.value.toUpperCase())}
            />
          </Field>
          {setup.error ? <p className="text-sm text-destructive">{setup.error.message}</p> : null}
          <Button type="submit" disabled={setup.isPending}>
            {setup.isPending ? 'Creating…' : 'Create install'}
          </Button>
        </form>
      </Card>
    </div>
  )
}

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid gap-1.5">
      <Label>{label}</Label>
      {children}
    </div>
  )
}
