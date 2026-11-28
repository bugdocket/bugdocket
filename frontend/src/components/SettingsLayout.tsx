import { useQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { Shell } from '@/components/Shell'
import { api } from '@/lib/api'

export function SettingsLayout() {
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const role = boot.data?.user?.role

  if (boot.isLoading) {
    return (
      <Shell>
        <p className="text-sm text-muted-foreground">Loading…</p>
      </Shell>
    )
  }
  if (role !== 'owner') {
    return (
      <Shell>
        <h1 className="text-xl font-semibold tracking-tight">Settings</h1>
        <p className="mt-2 text-sm text-muted-foreground">Only owners can change organisation settings.</p>
      </Shell>
    )
  }

  return (
    <Shell>
      <Outlet />
    </Shell>
  )
}
