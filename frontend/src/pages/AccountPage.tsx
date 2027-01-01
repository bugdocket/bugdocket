import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { AccountBreadcrumb } from '@/components/AccountBreadcrumb'
import { Field } from '@/components/Field'
import { UserAvatar } from '@/components/UserAvatar'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { passwordError } from '@/lib/errors'

function pictureErrorMessage(err: Error | null) {
  const msg = err?.message.trim()
  return msg || 'Could not update picture'
}

export function AccountPage() {
  const qc = useQueryClient()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const user = boot.data?.user
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [currentPassword, setCurrentPassword] = useState('')
  const [emailPassword, setEmailPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')

  useEffect(() => {
    if (!user) return
    setName(user.name)
    setEmail(user.email)
  }, [user])

  const upload = useMutation({
    mutationFn: (file: File) => api.uploadAvatar(file),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['bootstrap'] }),
  })
  const removePhoto = useMutation({
    mutationFn: api.deleteAvatar,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['bootstrap'] }),
  })

  const pictureError = upload.error ?? removePhoto.error
  const emailChanged = !!user && email.trim().toLowerCase() !== user.email.toLowerCase()

  const saveProfile = useMutation({
    mutationFn: () => {
      if (!name.trim()) return Promise.reject(new Error('Enter a name.'))
      return api.updateMe({
        name,
        email,
        ...(emailChanged ? { current_password: emailPassword } : {}),
      })
    },
    onSuccess: () => {
      if (emailChanged) setEmailPassword('')
      qc.invalidateQueries({ queryKey: ['bootstrap'] })
    },
  })

  const savePassword = useMutation({
    mutationFn: () => {
      const issue = passwordError(newPassword)
      if (issue) return Promise.reject(new Error(issue))
      if (newPassword !== confirmPassword) {
        return Promise.reject(new Error('Passwords do not match.'))
      }
      return api.updateMe({ name, email, current_password: currentPassword, new_password: newPassword })
    },
    onSuccess: () => {
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
      qc.invalidateQueries({ queryKey: ['bootstrap'] })
    },
  })

  return (
    <>
      <AccountBreadcrumb crumbs={[{ label: 'Profile' }]} />
      <div className="mb-4">
        <h1 className="text-xl font-semibold tracking-tight">Profile</h1>
        <p className="mt-1 text-sm text-muted-foreground">Name, email, password, and picture.</p>
      </div>
      <div className="grid gap-8">
      <Card className="grid gap-3">
        <Field label="Picture">
          <div className="flex items-center gap-3">
            <UserAvatar
              name={user?.name}
              email={user?.email}
              hasAvatar={user?.has_avatar}
              rev={boot.dataUpdatedAt}
              tone="page"
              className="size-14 text-sm"
            />
            <div className="flex flex-wrap gap-2">
              <Button type="button" variant="outline" size="sm" className="relative">
                {upload.isPending ? 'Uploading…' : 'Choose picture'}
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/gif,image/webp"
                  className="absolute inset-0 cursor-pointer opacity-0"
                  disabled={upload.isPending}
                  onChange={(e) => {
                    const file = e.target.files?.[0]
                    e.target.value = ''
                    if (!file) return
                    removePhoto.reset()
                    upload.mutate(file)
                  }}
                />
              </Button>
              {user?.has_avatar ? (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={removePhoto.isPending}
                  onClick={() => {
                    upload.reset()
                    removePhoto.mutate()
                  }}
                >
                  Remove
                </Button>
              ) : null}
            </div>
          </div>
          <p className="text-xs text-muted-foreground">JPEG, PNG, GIF, or WebP. 2 MB max.</p>
          {pictureError ? (
            <div
              role="alert"
              className="flex gap-2 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
            >
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
              <p>{pictureErrorMessage(pictureError)}</p>
            </div>
          ) : null}
        </Field>
      </Card>

      <Card>
      <form
        aria-label="Profile"
        className="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          saveProfile.mutate()
        }}
      >
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} required autoComplete="name" />
        </Field>
        <Field label="Email">
          <Input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" />
        </Field>
        {emailChanged ? (
          <Field label="Current password">
            <Input
              type="password"
              value={emailPassword}
              onChange={(e) => setEmailPassword(e.target.value)}
              required
              autoComplete="current-password"
            />
          </Field>
        ) : null}
        {user ? <p className="text-xs text-muted-foreground">Role: {user.role}</p> : null}
        {saveProfile.error ? <p className="text-sm text-destructive">{saveProfile.error.message}</p> : null}
        {saveProfile.isSuccess ? <p className="text-sm text-muted-foreground">Saved.</p> : null}
        <Button type="submit" className="w-fit" disabled={saveProfile.isPending}>
          {saveProfile.isPending ? 'Saving…' : 'Save'}
        </Button>
      </form>
      </Card>

      <Card>
      <form
        aria-label="Password"
        className="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          savePassword.mutate()
        }}
      >
        <h2 className="text-sm font-medium">Password</h2>
        <Field label="Current password">
          <Input
            type="password"
            value={currentPassword}
            onChange={(e) => setCurrentPassword(e.target.value)}
            required
            autoComplete="current-password"
          />
        </Field>
        <Field label="New password">
          <Input
            type="password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
            required
            minLength={10}
            autoComplete="new-password"
          />
        </Field>
        <Field label="Confirm new password">
          <Input
            type="password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            required
            minLength={10}
            autoComplete="new-password"
          />
        </Field>
        {savePassword.error ? <p className="text-sm text-destructive">{savePassword.error.message}</p> : null}
        {savePassword.isSuccess ? <p className="text-sm text-muted-foreground">Password updated.</p> : null}
        <Button type="submit" className="w-fit" disabled={savePassword.isPending}>
          {savePassword.isPending ? 'Saving…' : 'Update password'}
        </Button>
      </form>
      </Card>
      </div>
    </>
  )
}
