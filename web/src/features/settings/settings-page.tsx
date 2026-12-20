import {
  Cloud,
  Cpu,
  HardDriveDownload,
  MapPin,
  Router,
  Shield,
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
    <div className="flex flex-col gap-5">
      <h1 className="text-xl font-bold tracking-tight">{t.settings.title}</h1>

      <div className="flex flex-col gap-5 lg:flex-row lg:items-start lg:gap-6">
        <aside className="flex flex-col gap-4 lg:w-60 lg:shrink-0">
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
                              ? "bg-emerald-500/12 font-medium text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400"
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
            className="flex gap-1.5 overflow-x-auto pb-1 lg:hidden"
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
                        ? "border-emerald-500/25 bg-emerald-500/12 font-medium text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400"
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

        <div className="min-w-0 flex-1 @container">
          <Outlet />
        </div>
      </div>
    </div>
  )
}
