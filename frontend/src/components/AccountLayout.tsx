import { Outlet } from '@tanstack/react-router'
import { Shell } from '@/components/Shell'

export function AccountLayout() {
  return (
    <Shell>
      <Outlet />
    </Shell>
  )
}
