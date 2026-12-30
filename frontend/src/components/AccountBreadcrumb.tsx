import { SettingsBreadcrumb, type Crumb } from '@/components/SettingsBreadcrumb'

export function AccountBreadcrumb({ crumbs }: { crumbs: Crumb[] }) {
  return <SettingsBreadcrumb crumbs={crumbs} rootLabel="Account" rootTo="/account" />
}
