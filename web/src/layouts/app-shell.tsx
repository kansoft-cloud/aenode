import * as React from "react"
import {
  ChevronsUpDown,
  Cpu,
  FileText,
  History,
  Layers,
  LayoutGrid,
  Loader2,
  LogOut,
  MapPin,
  Menu,
  Router,
  Settings,
  SlidersHorizontal,
  User,
  Zap,
} from "lucide-react"
import { NavLink, Outlet, useLocation, useNavigate } from "react-router"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerTitle,
} from "@/components/ui/drawer"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Separator } from "@/components/ui/separator"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarRail,
  SidebarTrigger,
} from "@/components/ui/sidebar"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useAuth } from "@/features/auth/auth-context"
import {
  getSettingsNavGroups,
  type SettingsNavGroup,
} from "@/features/settings/settings-nav"
import { useI18n } from "@/i18n"
import { RouteErrorBoundary } from "@/shared/components/app-error-boundary"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { TopControls } from "@/shared/components/top-controls"
import { WsStatusBadge } from "@/shared/components/ws-status-badge"
import { apiCursorRequest } from "@/shared/lib/api-client"
import { withBasePath } from "@/shared/lib/base-path"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsTopic } from "@/shared/lib/ws-client"

interface NavItem {
  to: string
  label: string
  icon: React.ComponentType<{ className?: string }>
  end?: boolean
  badge?: number
}

function isRouteActive(pathname: string, to: string, end?: boolean): boolean {
  if (end || to === "/") return pathname === to
  return pathname === to || pathname.startsWith(`${to}/`)
}

export function AppShell() {
  const { t } = useI18n()
  const { user, signOut } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const [pendingPairings, setPendingPairings] = React.useState(0)
  const [userMenuOpen, setUserMenuOpen] = React.useState(false)
  const [drawerOpen, setDrawerOpen] = React.useState(false)
  const [logoutConfirmOpen, setLogoutConfirmOpen] = React.useState(false)
  const [loggingOut, setLoggingOut] = React.useState(false)
  const [nodeVersion, setNodeVersion] = React.useState<{
    version: string
    commit?: string
    build_date?: string
  } | null>(null)

  const perms = user?.role?.permissions
  const canViewOverview =
    hasPermission(perms, "device", "read") ||
    hasPermission(perms, "controller", "read") ||
    hasPermission(perms, "zone", "read") ||
    hasPermission(perms, "system", "read")
  const canReadDevices = hasPermission(perms, "device", "read")
  const canReadZones = hasPermission(perms, "zone", "read")
  const canReadControllers = hasPermission(perms, "controller", "read")
  const canReadAutomations = hasPermission(perms, "automation", "read")
  const canReadSystem = hasPermission(perms, "system", "read")

  const refreshPairings = React.useCallback(() => {
    if (!canReadControllers) return
    void apiCursorRequest<{ status: string }>("/api/v1/controllers/pairings")
      .then((page) => {
        setPendingPairings(page.items.filter((p) => p.status === "pending").length)
      })
      .catch(() => {
        // Ignore if user has no controller:read permission or offline
      })
  }, [canReadControllers])

  React.useEffect(() => {
    refreshPairings()
  }, [refreshPairings])

  React.useEffect(() => {
    const controller = new AbortController()
    fetch(withBasePath("/api/v1/health"), { signal: controller.signal })
      .then((res) => (res.ok ? res.json() : null))
      .then((data: { version?: unknown; commit?: unknown; build_date?: unknown } | null) => {
        if (data && typeof data.version === "string" && data.version) {
          setNodeVersion({
            version: data.version,
            commit: typeof data.commit === "string" && data.commit ? data.commit : undefined,
            build_date:
              typeof data.build_date === "string" && data.build_date
                ? data.build_date
                : undefined,
          })
        }
      })
      .catch(() => {
        // Ignore version fetch errors when offline
      })
    return () => controller.abort()
  }, [])

  useWsTopic("controller.pairing", refreshPairings)

  const handleConfirmLogout = React.useCallback(async () => {
    setLoggingOut(true)
    try {
      await signOut()
    } finally {
      setLoggingOut(false)
      setLogoutConfirmOpen(false)
    }
  }, [signOut])

  const groups: { label: string; items: NavItem[] }[] = [
    {
      label: t.nav.groups.operate,
      items: [
        ...(canViewOverview ? [{ to: "/", label: t.nav.overview, icon: LayoutGrid, end: true }] : []),
        ...(canReadDevices ? [{ to: "/operations", label: t.nav.operations, icon: SlidersHorizontal }] : []),
        ...(canReadAutomations
          ? [
              { to: "/automations", label: t.nav.automations, icon: Zap },
              { to: "/scenes", label: t.nav.scenes, icon: Layers },
            ]
          : []),
      ],
    },
    {
      label: t.nav.groups.infra,
      items: [
        ...(canReadDevices ? [{ to: "/devices", label: t.nav.devices, icon: Cpu }] : []),
        ...(canReadZones ? [{ to: "/zones", label: t.nav.zones, icon: MapPin }] : []),
        ...(canReadControllers
          ? [
              {
                to: "/controllers",
                label: t.nav.controllers,
                icon: Router,
                badge: pendingPairings,
              },
            ]
          : []),
      ],
    },
    {
      label: t.nav.groups.system,
      items: [
        ...(canReadSystem ? [{ to: "/logs/system", label: t.system.logs.system, icon: FileText }] : []),
        ...(canReadAutomations ? [{ to: "/logs/activity", label: t.system.logs.automation, icon: History }] : []),
        { to: "/settings", label: t.nav.settings, icon: Settings },
      ],
    },
  ].filter((g) => g.items.length > 0)

  const mobilePrimary: NavItem[] = [
    ...(canViewOverview ? [{ to: "/", label: t.nav.overview, icon: LayoutGrid, end: true }] : []),
    ...(canReadDevices ? [{ to: "/operations", label: t.nav.operations, icon: SlidersHorizontal }] : []),
    ...(canReadAutomations
      ? [
          { to: "/automations", label: t.nav.automations, icon: Zap },
          { to: "/scenes", label: t.nav.scenes, icon: Layers },
        ]
      : []),
    ...(canReadControllers
      ? [
          {
            to: "/controllers",
            label: t.nav.controllers,
            icon: Router,
            badge: pendingPairings,
          },
        ]
      : []),
  ]

  const isDrawerRouteActive = ["/devices", "/zones", "/logs", "/settings"].some(
    (prefix) => isRouteActive(location.pathname, prefix)
  )
  const isProfileActive = isRouteActive(location.pathname, "/settings/profile")

  const drawerGroups: SettingsNavGroup[] = [
    {
      key: "infra",
      label: t.nav.groups.infra,
      items: [
        ...(canReadDevices ? [{ to: "/devices", label: t.nav.devices, icon: Cpu }] : []),
        ...(canReadZones ? [{ to: "/zones", label: t.nav.zones, icon: MapPin }] : []),
      ],
    },
    {
      key: "logs",
      label: t.nav.logs,
      items: [
        ...(canReadSystem
          ? [{ to: "/logs/system", label: t.system.logs.system, icon: FileText }]
          : []),
        ...(canReadAutomations
          ? [{ to: "/logs/activity", label: t.system.logs.automation, icon: History }]
          : []),
      ],
    },
    ...getSettingsNavGroups(perms, t, { includeProfile: false }),
  ].filter((group) => group.items.length > 0)

  const avatarInitial = (user?.display_name || user?.username || "U")
    .slice(0, 1)
    .toUpperCase()

  return (
    <TooltipProvider>
      <SidebarProvider className="h-dvh overflow-hidden">
        {/* Desktop shadcn Sidebar (fixed height, no scroll) */}
        <Sidebar collapsible="icon">
          <SidebarHeader className="h-14 justify-center border-b">
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  size="lg"
                  asChild
                  tooltip={nodeVersion ? `${t.appName} · ${nodeVersion.version}` : t.appName}
                >
                  <NavLink to="/">
                    <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                      <img src={withBasePath("/pwa-192x192.png")} alt="" className="size-5 object-contain" />
                    </div>
                    <div className="grid min-w-0 flex-1 text-left leading-tight">
                      <span className="truncate font-semibold">{t.appName}</span>
                      {nodeVersion &&
                        (nodeVersion.commit || nodeVersion.build_date ? (
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <span className="w-fit max-w-full truncate text-[11px] text-muted-foreground tabular-nums">
                                {nodeVersion.version}
                              </span>
                            </TooltipTrigger>
                            <TooltipContent side="right">
                              <div className="flex flex-col gap-0.5 text-[11px]">
                                {nodeVersion.commit && (
                                  <span>commit: {nodeVersion.commit}</span>
                                )}
                                {nodeVersion.build_date && (
                                  <span>built: {nodeVersion.build_date}</span>
                                )}
                              </div>
                            </TooltipContent>
                          </Tooltip>
                        ) : (
                          <span className="truncate text-[11px] text-muted-foreground tabular-nums">
                            {nodeVersion.version}
                          </span>
                        ))}
                    </div>
                  </NavLink>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarHeader>

          <SidebarContent className="overflow-hidden">
            {groups.map((group) => (
              <SidebarGroup key={group.label}>
                <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
                <SidebarGroupContent>
                  <SidebarMenu>
                    {group.items.map((item) => {
                      const Icon = item.icon
                      const active = isRouteActive(
                        location.pathname,
                        item.to,
                        item.end
                      )
                      return (
                        <SidebarMenuItem key={item.to}>
                          <SidebarMenuButton
                            asChild
                            isActive={active}
                            tooltip={item.label}
                            className="data-active:bg-primary/20 data-active:text-primary dark:data-active:bg-emerald-500/18 dark:data-active:text-emerald-400"
                          >
                            <NavLink to={item.to} end={item.end}>
                              <Icon />
                              <span>{item.label}</span>
                            </NavLink>
                          </SidebarMenuButton>
                          {item.badge !== undefined && item.badge > 0 && (
                            <SidebarMenuBadge className="bg-amber-500/15 text-amber-600 tabular-nums dark:text-amber-400">
                              {item.badge}
                            </SidebarMenuBadge>
                          )}
                        </SidebarMenuItem>
                      )
                    })}
                  </SidebarMenu>
                </SidebarGroupContent>
              </SidebarGroup>
            ))}
          </SidebarContent>

          <SidebarFooter className="border-t">
            <SidebarMenu>
              <SidebarMenuItem>
                <Popover open={userMenuOpen} onOpenChange={setUserMenuOpen}>
                  <PopoverTrigger asChild>
                    <SidebarMenuButton
                      size="lg"
                      tooltip={user?.display_name || user?.username || t.settings.tabs.account}
                    >
                      <Avatar>
                        <AvatarFallback className="bg-primary/20 text-xs font-semibold text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                          {(user?.display_name || user?.username || "U")
                            .slice(0, 1)
                            .toUpperCase()}
                        </AvatarFallback>
                      </Avatar>
                      <div className="grid min-w-0 flex-1 text-left text-sm leading-tight">
                        <span className="truncate font-semibold">
                          {user?.display_name || user?.username || "-"}
                        </span>
                        <span className="truncate text-xs text-muted-foreground">
                          @{user?.username}
                        </span>
                      </div>
                      <ChevronsUpDown className="ml-auto size-4 shrink-0 text-muted-foreground" />
                    </SidebarMenuButton>
                  </PopoverTrigger>
                  <PopoverContent
                    side="top"
                    align="start"
                    className="w-56 gap-0.5 p-1.5"
                  >
                    <div className="px-2 py-1.5">
                      <p className="truncate text-sm font-semibold">
                        {user?.display_name || user?.username}
                      </p>
                      <p className="truncate text-xs text-muted-foreground">
                        @{user?.username}
                      </p>
                    </div>
                    <Separator className="my-1" />
                    <button
                      type="button"
                      onClick={() => {
                        setUserMenuOpen(false)
                        navigate("/settings/profile")
                      }}
                      className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-sm transition-colors hover:bg-muted"
                    >
                      <User className="size-4" />
                      <span>{t.settings.tabs.account}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setUserMenuOpen(false)
                        setLogoutConfirmOpen(true)
                      }}
                      className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-sm text-destructive transition-colors hover:bg-destructive/10"
                    >
                      <LogOut className="size-4" />
                      <span>{t.session.logout}</span>
                    </button>
                  </PopoverContent>
                </Popover>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarFooter>

          <SidebarRail />
        </Sidebar>

        {/* Main Content Area: only <main> scrolls */}
        <SidebarInset className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <header className="fixed inset-x-0 top-0 z-40 shrink-0 border-b border-sidebar-border bg-sidebar pt-[env(safe-area-inset-top)] md:static md:inset-x-auto md:top-auto md:z-auto md:pt-0">
            <div className="flex h-14 items-center justify-between px-4 md:px-6">
              <div className="flex items-center gap-2">
                <SidebarTrigger className="hidden md:inline-flex" />
                <button
                  type="button"
                  onClick={() => setDrawerOpen(true)}
                  aria-label="Menu"
                  className={`relative inline-flex size-8 items-center justify-center rounded-md transition-colors hover:bg-muted md:hidden ${
                    drawerOpen || isDrawerRouteActive
                      ? "text-primary dark:text-emerald-400"
                      : "text-foreground"
                  }`}
                >
                  <Menu className="size-5" />
                  {isDrawerRouteActive && !drawerOpen && (
                    <span className="absolute top-1.5 right-1.5 size-1.5 rounded-full bg-primary dark:bg-emerald-400" />
                  )}
                </button>
                <div className="flex items-center gap-2 md:hidden">
                  <div className="flex size-7 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                    <img src={withBasePath("/pwa-192x192.png")} alt="" className="size-4 object-contain" />
                  </div>
                  <div className="grid min-w-0 leading-tight">
                    <span className="truncate text-sm font-semibold">{t.appName}</span>
                    {nodeVersion && (
                      <span className="truncate text-[11px] text-muted-foreground tabular-nums">
                        {nodeVersion.version}
                      </span>
                    )}
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-1.5">
                <WsStatusBadge />
                <TopControls />
              </div>
            </div>
          </header>

          <main className="min-h-0 flex-1 overflow-y-auto pt-[calc(3.5rem+env(safe-area-inset-top))] md:pt-0">
            <div className="mx-auto w-full max-w-[1440px] px-4 pt-4 pb-[calc(6rem+var(--mobile-nav-safe-bottom))] md:px-6 md:py-6">
              <RouteErrorBoundary>
                <React.Suspense
                  fallback={
                    <div className="flex min-h-[40vh] items-center justify-center">
                      <Loader2 className="size-5 animate-spin text-muted-foreground" />
                    </div>
                  }
                >
                  <Outlet />
                </React.Suspense>
              </RouteErrorBoundary>
            </div>
          </main>
        </SidebarInset>

        {/* Mobile Bottom Tab Bar */}
        <nav
          aria-label="Primary"
          className="fixed inset-x-0 bottom-0 z-40 flex h-[calc(4rem+var(--mobile-nav-safe-bottom))] items-center justify-around border-t border-sidebar-border bg-sidebar px-1 pb-[var(--mobile-nav-safe-bottom)] md:hidden"
        >
          {mobilePrimary.map((item) => {
            const Icon = item.icon
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-0.5 py-1 text-[10px] leading-tight font-medium transition-colors ${
                    isActive ? "text-primary dark:text-emerald-400" : "text-muted-foreground"
                  }`
                }
              >
                <div className="relative">
                  <Icon className="size-5" />
                  {item.badge !== undefined && item.badge > 0 && (
                    <span className="absolute -top-1 -right-2 flex min-w-4 items-center justify-center rounded-full bg-amber-500 px-1 text-[10px] font-bold text-white tabular-nums">
                      {item.badge}
                    </span>
                  )}
                </div>
                <span className="max-w-full truncate">{item.label}</span>
              </NavLink>
            )
          })}
        </nav>

        {/* Mobile Left Drawer */}
        <Drawer
          direction="left"
          open={drawerOpen}
          repositionInputs={false}
          onOpenChange={setDrawerOpen}
        >
          <DrawerContent className="gap-0 bg-sidebar p-0 text-sidebar-foreground data-[vaul-drawer-direction=left]:w-[82vw] data-[vaul-drawer-direction=left]:max-w-xs data-[vaul-drawer-direction=left]:rounded-none data-[vaul-drawer-direction=left]:sm:max-w-xs">
            <DrawerTitle className="sr-only">{t.appName}</DrawerTitle>
            <DrawerDescription className="sr-only">{t.nav.groups.system}</DrawerDescription>

            <div className="shrink-0 border-b border-sidebar-border p-2 pt-[calc(0.5rem+env(safe-area-inset-top))]">
              <SidebarMenu>
                <SidebarMenuItem>
                  <SidebarMenuButton
                    size="lg"
                    isActive={isProfileActive}
                    onClick={() => {
                      setDrawerOpen(false)
                      navigate("/settings/profile")
                    }}
                    className="data-active:bg-primary/20 data-active:text-primary dark:data-active:bg-emerald-500/18 dark:data-active:text-emerald-400"
                  >
                    <Avatar>
                      <AvatarFallback className="bg-primary/20 text-xs font-semibold text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                        {avatarInitial}
                      </AvatarFallback>
                    </Avatar>
                    <div className="grid min-w-0 flex-1 text-left text-sm leading-tight">
                      <span className="truncate font-semibold">
                        {user?.display_name || user?.username || t.settings.tabs.account}
                      </span>
                      <span className="truncate text-xs text-muted-foreground">
                        @{user?.username ?? "-"} · {user?.role?.name ?? "-"}
                      </span>
                    </div>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              </SidebarMenu>
            </div>

            <div className="min-h-0 flex-1 overflow-y-auto">
              {drawerGroups.map((group) => (
                <SidebarGroup key={group.key}>
                  <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
                  <SidebarGroupContent>
                    <SidebarMenu>
                      {group.items.map((item) => {
                        const Icon = item.icon
                        const active = isRouteActive(location.pathname, item.to)
                        return (
                          <SidebarMenuItem key={item.to}>
                            <SidebarMenuButton
                              isActive={active}
                              onClick={() => {
                                setDrawerOpen(false)
                                navigate(item.to)
                              }}
                              className="h-9 data-active:bg-primary/20 data-active:text-primary dark:data-active:bg-emerald-500/18 dark:data-active:text-emerald-400"
                            >
                              <Icon />
                              <span>{item.label}</span>
                            </SidebarMenuButton>
                          </SidebarMenuItem>
                        )
                      })}
                    </SidebarMenu>
                  </SidebarGroupContent>
                </SidebarGroup>
              ))}

              {nodeVersion && (
                <p className="px-4 py-2 text-xs text-muted-foreground tabular-nums">
                  {t.appName} {nodeVersion.version}
                  {nodeVersion.commit ? ` (${nodeVersion.commit})` : ""}
                </p>
              )}
            </div>

            <div className="shrink-0 border-t border-sidebar-border p-2 pb-[calc(0.5rem+var(--mobile-nav-safe-bottom))]">
              <Button
                type="button"
                variant="destructive"
                className="w-full"
                onClick={() => {
                  setDrawerOpen(false)
                  setLogoutConfirmOpen(true)
                }}
              >
                <LogOut />
                <span>{t.session.logout}</span>
              </Button>
            </div>
          </DrawerContent>
        </Drawer>

        <ConfirmSheet
          open={logoutConfirmOpen}
          onClose={() => setLogoutConfirmOpen(false)}
          onConfirm={() => void handleConfirmLogout()}
          title={t.session.logout}
          description={t.session.logoutConfirm}
          confirmLabel={t.session.logout}
          variant="destructive"
          loading={loggingOut}
        />
      </SidebarProvider>
    </TooltipProvider>
  )
}
