import { Navigate, NavLink, Outlet, useLocation, useMatch } from "react-router"
import { useAuth } from "@/features/auth/auth-context"
import { useIsMobile } from "@/hooks/use-mobile"
import { useI18n } from "@/i18n"
import { getSettingsNavGroups } from "./settings-nav"

export function SettingsPage() {
  const { t } = useI18n()
  const { user } = useAuth()
  const isMobile = useIsMobile()
  const location = useLocation()
  const isSettingsIndex = useMatch("/settings")

  const groups = getSettingsNavGroups(user?.role?.permissions, t)
  const allItems = groups.flatMap((group) => group.items)

  if (isSettingsIndex && allItems.length > 0) {
    return <Navigate to={allItems[0].to} replace />
  }

  if (isMobile) {
    const activeItem = allItems.find(
      (item) =>
        location.pathname === item.to ||
        location.pathname.startsWith(`${item.to}/`)
    )

    return (
      <div className="flex flex-col gap-4">
        <h1 className="truncate text-xl font-bold tracking-tight">
          {activeItem?.label ?? t.settings.title}
        </h1>

        <div className="min-w-0 @container">
          <Outlet />
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-[calc(100dvh-6.5rem)] flex-col gap-4">
      <h1 className="shrink-0 text-xl font-bold tracking-tight">{t.settings.title}</h1>

      <div className="flex min-h-0 flex-1 flex-row overflow-hidden rounded-xl border bg-card">
        <aside className="flex w-52 shrink-0 flex-col gap-4 overflow-y-auto border-r bg-muted/20 p-4 lg:w-60">
          <nav
            aria-label={t.settings.title}
            className="flex flex-col gap-4"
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
        </aside>

        <div className="min-h-0 min-w-0 flex-1 overflow-y-auto p-6 @container">
          <Outlet />
        </div>
      </div>
    </div>
  )
}
