import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { BrandMark } from '@/components/BrandMark'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { errorMessage } from '@/lib/errors'

export function LoginPage() {
  const navigate = useNavigate()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const login = useMutation({
    mutationFn: () => api.login(email, password),
    onSuccess: async () => {
      const nextBoot = await api.bootstrap()
      const next = nextBoot.needs_setup || nextBoot.needs_onboarding ? '/setup' : '/issues'
      navigate({ to: next })
    },
  })

  useEffect(() => {
    if (boot.data?.login_email) setEmail(boot.data.login_email)
  }, [boot.data?.login_email])

  return (
    <div className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-4">
      <div className="mb-6 flex items-center justify-center gap-1.5 text-primary dark:text-foreground">
        <BrandMark tone="page" />
        <h1 className="text-[22px] leading-7 font-semibold tracking-tight">bugdocket</h1>
      </div>
      {boot.error ? (
        <p className="mb-3 text-center text-sm text-destructive">
          {errorMessage(boot.error, 'Could not load sign-in details. You can still sign in.')}
        </p>
      ) : null}
      <Card>
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            login.mutate()
          }}
        >
          <div className="grid gap-1.5">
            <Label>Email</Label>
            <Input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="username" />
          </div>
          <div className="grid gap-1.5">
            <Label>Password</Label>
            <Input type="password" required value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" />
          </div>
          {login.error ? <p className="text-sm text-destructive">{login.error.message}</p> : null}
          <Button type="submit" disabled={login.isPending}>
            Sign in
          </Button>
        </form>
      </Card>
      {boot.data?.version ? <p className="mt-4 text-center text-xs text-muted-foreground">{boot.data.version}</p> : null}
    </div>
  )
}
