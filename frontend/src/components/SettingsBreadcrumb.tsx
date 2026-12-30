import { Fragment } from 'react'
import { Link, type LinkProps } from '@tanstack/react-router'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'

export type Crumb = {
  label: string
  to?: LinkProps['to']
}

export function SettingsBreadcrumb({
  crumbs,
  rootLabel = 'Settings',
  rootTo = '/settings',
}: {
  crumbs: Crumb[]
  rootLabel?: string
  rootTo?: LinkProps['to']
}) {
  const items: Crumb[] = [{ label: rootLabel, to: rootTo }, ...crumbs]
  return (
    <Breadcrumb className="mb-4">
      <BreadcrumbList>
        {items.map((item, i) => {
          const last = i === items.length - 1
          return (
            <Fragment key={`${item.label}-${i}`}>
              {i > 0 ? <BreadcrumbSeparator /> : null}
              <BreadcrumbItem>
                {last ? (
                  <BreadcrumbPage>{item.label}</BreadcrumbPage>
                ) : item.to ? (
                  <BreadcrumbLink asChild>
                    <Link to={item.to} activeOptions={{ exact: true }}>
                      {item.label}
                    </Link>
                  </BreadcrumbLink>
                ) : (
                  <span>{item.label}</span>
                )}
              </BreadcrumbItem>
            </Fragment>
          )
        })}
      </BreadcrumbList>
    </Breadcrumb>
  )
}
