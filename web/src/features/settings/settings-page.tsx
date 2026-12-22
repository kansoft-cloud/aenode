import {
  Cloud,
  Cpu,
  HardDriveDownload,
  MapPin,
  Router,
  Shield,
  Smartphone,
  User,
  Users,
  type LucideIcon,
} from "lucide-react"
import { Navigate, NavLink, Outlet, useMatch } from "react-router"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"

interface SettingsNavItem {
  to: string
  label: string
  icon: LucideIcon
}

interface SettingsNavGroup {
  key: string
  label: string
  items: SettingsNavItem[]
}

export function SettingsPage() {
  const { t } = useI18n()
  const { user } = useAuth()
  const isSettingsIndex = useMatch("/settings")

  const perms = user?.role?.permissions
  const canSeeUsers = hasPermission(perms, "user", "read")
  const canSeeZones = hasPermission(perms, "zone", "read")
  const canSeeDevices = hasPermission(perms, "device", "read")
  const canSeeControllers = hasPermission(perms, "controller", "read")
  const canSeeCloud = hasPermission(perms, "system", "read")
  const canSeeBackup = hasPermission(perms, "system", "manage")

  const groups: SettingsNavGroup[] = [
    {
      key: "system",
      label: t.settings.groups.system,
      items: [
        {
          to: "/settings/profile",
          label: t.settings.tabs.account,
          icon: User,
        },
        ...(canSeeUsers
          ? [
              {
                to: "/settings/users",
                label: t.settings.users.title,
                icon: Users,
              },
              {
                to: "/settings/roles",
                label: t.settings.roles.title,
                icon: Shield,
              },
            ]
          : []),
        ...(canSeeCloud
          ? [
              {
                to: "/settings/cloud",
                label: t.settings.tabs.cloud,
                icon: Cloud,
              },
            ]
          : []),
        ...(canSeeBackup
          ? [
              {
                to: "/settings/backup",
                label: t.settings.tabs.backup,
                icon: HardDriveDownload,
              },
            ]
          : []),
        {
          to: "/settings/app",
          label: t.settings.tabs.app,
          icon: Smartphone,
        },
      ],
    },
    {
      key: "catalogs",
      label: t.settings.groups.catalogs,
      items: [
        ...(canSeeZones
          ? [
              {
                to: "/settings/zone-types",
                label: t.settings.types.zone,
                icon: MapPin,
              },
            ]
          : []),
        ...(canSeeDevices
          ? [
              {
                to: "/settings/device-types",
                label: t.settings.types.device,
                icon: Cpu,
              },
            ]
          : []),
        ...(canSeeControllers
          ? [
              {
                to: "/settings/controller-types",
                label: t.settings.types.controller,
                icon: Router,
              },
            ]
          : []),
      ],
    },
  ].filter((group) => group.items.length > 0)

  const allItems = groups.flatMap((group) => group.items)

  if (isSettingsIndex && allItems.length > 0) {
    return <Navigate to={allItems[0].to} replace />
  }

  return (
    <div className="flex h-[calc(100dvh-10.5rem)] flex-col gap-4 md:h-[calc(100dvh-6.5rem)]">
      <h1 className="shrink-0 text-xl font-bold tracking-tight">{t.settings.title}</h1>

      <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border bg-card lg:flex-row">
        <aside className="flex shrink-0 flex-col gap-4 border-b p-3 lg:w-60 lg:overflow-y-auto lg:border-r lg:border-b-0 lg:bg-muted/20 lg:p-4">
          <nav
            aria-label={t.settings.title}
            className="hidden flex-col gap-4 lg:flex"
          >
            {groups.map((group) => (
              <div key={group.key} className="flex flex-col gap-1">
                <p className="px-2 text-xs font-medium text-muted-foreground">
                  {group.label}
                </p>
                <div className="flex flex-col gap-0.5">
                  {group.items.map((item) => {
                    const Icon = item.icon
                    return (
                      <NavLink
                        key={item.to}
                        to={item.to}
                        className={({ isActive }) =>
                          `flex h-8 items-center gap-2 rounded-md px-2 text-sm transition-colors ${
                            isActive
                              ? "bg-primary/20 font-medium text-primary dark:bg-emerald-500/18 dark:text-emerald-400"
                              : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"
                          }`
                        }
                      >
                        <Icon className="size-4 shrink-0" />
                        <span className="truncate">{item.label}</span>
                      </NavLink>
                    )
                  })}
                </div>
              </div>
            ))}
          </nav>

          <nav
            aria-label={t.settings.title}
            className="flex gap-1.5 overflow-x-auto lg:hidden"
          >
            {allItems.map((item) => {
              const Icon = item.icon
              return (
                <NavLink
                  key={item.to}
                  to={item.to}
                  className={({ isActive }) =>
                    `flex h-8 shrink-0 items-center gap-2 rounded-md border px-2.5 text-sm transition-colors ${
                      isActive
                        ? "border-primary/45 bg-primary/20 font-medium text-primary dark:border-emerald-500/45 dark:bg-emerald-500/18 dark:text-emerald-400"
                        : "border-transparent bg-muted/50 text-muted-foreground hover:bg-muted hover:text-foreground"
                    }`
                  }
                >
                  <Icon className="size-4 shrink-0" />
                  <span>{item.label}</span>
                </NavLink>
              )
            })}
          </nav>
        </aside>

        <div className="min-h-0 min-w-0 flex-1 overflow-y-auto p-4 sm:p-6 @container">
          <Outlet />
        </div>
      </div>
    </div>
  )
}
