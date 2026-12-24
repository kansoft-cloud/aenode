import * as React from "react"
import {
  ChevronsUpDown,
  Cpu,
  FileText,
  History,
  Languages,
  Layers,
  LayoutGrid,
  LogOut,
  MapPin,
  Menu,
  Moon,
  Router,
  Settings,
  SlidersHorizontal,
  Sun,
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
import { Spinner } from "@/components/ui/spinner"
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
import { useTheme } from "@/components/theme-provider"
import { useAuth } from "@/features/auth/auth-context"
import {
  getSettingsNavGroups,
  type SettingsNavGroup,
} from "@/features/settings/settings-nav"
import { useI18n } from "@/i18n"
import { RouteErrorBoundary } from "@/shared/components/app-error-boundary"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { AppLogo } from "@/shared/components/app-logo"
import { TopControls } from "@/shared/components/top-controls"
import { WsStatusBadge } from "@/shared/components/ws-status-badge"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { withBasePath } from "@/shared/lib/base-path"
import { pairingsStore, usePendingPairings } from "@/shared/lib/pairings-store"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import type { PairingRequestItem } from "@/features/system/types"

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
  const { locale, setLocale, t } = useI18n()
  const { theme, setTheme } = useTheme()
  const isDark = theme === "dark"
  const { user, signOut } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const pendingPairings = usePendingPairings().length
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

  useDeferredEffect(() => {
    if (canReadControllers) {
      void pairingsStore.ensureLoaded()
    }
  }, [canReadControllers])

  useDeferredEffect((signal) => {
    fetch(withBasePath("/api/v1/health"), { signal })
      .then((res) => (res.ok ? res.json() : null))
      .then((data: { version?: unknown; commit?: unknown; build_date?: unknown } | null) => {
        if (signal.aborted) return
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
  }, [])

  useWsTopic(
    "controller.pairing",
    React.useCallback((msg: WsMessage) => {
      if (msg.type !== "event") return
      pairingsStore.applyWsEvent(
        msg.payload as { action?: string; pairing?: PairingRequestItem } | null
      )
    }, []),
    { skipSnapshot: true }
  )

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
      <SidebarProvider className="fixed inset-0 h-dvh min-h-0 overflow-hidden md:static">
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
                    <AppLogo />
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
                          >
                            <NavLink to={item.to} end={item.end}>
                              <Icon />
                              <span>{item.label}</span>
                            </NavLink>
                          </SidebarMenuButton>
                          {item.badge !== undefined && item.badge > 0 && (
                            <SidebarMenuBadge className="right-1.5 h-5 min-w-5 rounded-full bg-destructive px-1.5 text-[11px] font-semibold text-white tabular-nums peer-hover/menu-button:text-white peer-data-active/menu-button:text-white">
                              {item.badge > 99 ? "99+" : item.badge}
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
                        <AvatarFallback className="text-xs font-semibold">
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
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setUserMenuOpen(false)
                        navigate("/settings/profile")
                      }}
                      className="w-full justify-start"
                    >
                      <User data-icon="inline-start" />
                      <span>{t.settings.tabs.account}</span>
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setUserMenuOpen(false)
                        setLogoutConfirmOpen(true)
                      }}
                      className="w-full justify-start text-destructive hover:bg-destructive/10 hover:text-destructive"
                    >
                      <LogOut data-icon="inline-start" />
                      <span>{t.session.logout}</span>
                    </Button>
                  </PopoverContent>
                </Popover>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarFooter>

          <SidebarRail />
        </Sidebar>

        {/* Main Content Area: 3-band flex on mobile (header / main / nav), only <main> scrolls on desktop */}
        <SidebarInset className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <header className="z-40 shrink-0 border-b border-sidebar-border bg-sidebar pt-[env(safe-area-inset-top)] md:z-auto md:pt-0">
            <div className="flex h-14 items-center justify-between px-4 md:px-6">
              <div className="flex items-center gap-2">
                <SidebarTrigger className="hidden md:inline-flex" />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => setDrawerOpen(true)}
                  aria-label="Menu"
                  className={`md:hidden ${
                    drawerOpen || isDrawerRouteActive
                      ? "text-primary"
                      : "text-muted-foreground"
                  }`}
                >
                  <Menu className="size-5" />
                </Button>
                <div className="flex items-center gap-2 md:hidden">
                  <AppLogo size="sm" />
                  <span className="truncate text-sm font-semibold">{t.appName}</span>
                </div>
              </div>

              <div className="flex items-center gap-1.5">
                <WsStatusBadge />
                <div className="hidden md:flex">
                  <TopControls />
                </div>
              </div>
            </div>
          </header>

          <main className="flex min-h-0 flex-1 flex-col overflow-hidden md:block md:overflow-y-auto md:has-[[data-page-fixed]]:overflow-hidden">
            <div className="mx-auto flex h-full min-h-0 w-full max-w-[1440px] flex-1 flex-col px-4 pt-4 pb-0 md:block md:h-auto md:px-6 md:py-6 md:has-[[data-page-fixed]]:flex md:has-[[data-page-fixed]]:h-full md:has-[[data-page-fixed]]:flex-col">
              <RouteErrorBoundary>
                <React.Suspense
                  fallback={
                    <div className="flex min-h-[40vh] items-center justify-center">
                      <Spinner className="size-5 text-muted-foreground" />
                    </div>
                  }
                >
                  <Outlet />
                </React.Suspense>
              </RouteErrorBoundary>
            </div>
          </main>

          {/* Mobile Bottom Tab Bar */}
          <nav
            aria-label="Primary"
            className="z-40 flex h-[calc(3.25rem+var(--mobile-nav-safe-bottom))] shrink-0 items-center justify-around border-t border-sidebar-border bg-sidebar px-1 pb-[var(--mobile-nav-safe-bottom)] md:hidden"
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
                      isActive ? "text-primary" : "text-muted-foreground"
                    }`
                  }
                >
                  <div className="relative">
                    <Icon className="size-5" />
                    {item.badge !== undefined && item.badge > 0 && (
                      <span className="absolute -top-1 -right-2 flex h-4 min-w-4 items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-bold text-white tabular-nums">
                        {item.badge > 99 ? "99+" : item.badge}
                      </span>
                    )}
                  </div>
                  <span className="max-w-full truncate">{item.label}</span>
                </NavLink>
              )
            })}
          </nav>
        </SidebarInset>

        {/* Mobile Left Drawer */}
        <Drawer
          direction="left"
          open={drawerOpen}
          repositionInputs={false}
          onOpenChange={setDrawerOpen}
        >
          <DrawerContent className="h-dvh gap-0 overflow-hidden bg-sidebar p-0 text-sidebar-foreground data-[vaul-drawer-direction=left]:w-[82vw] data-[vaul-drawer-direction=left]:max-w-xs data-[vaul-drawer-direction=left]:rounded-none data-[vaul-drawer-direction=left]:sm:max-w-xs">
            <DrawerTitle className="sr-only">{t.appName}</DrawerTitle>
            <DrawerDescription className="sr-only">{t.nav.groups.system}</DrawerDescription>

            <div className="shrink-0 border-b border-sidebar-border p-2 pt-[calc(0.5rem+env(safe-area-inset-top))]">
              <SidebarMenu>
                <SidebarMenuItem>
                  <SidebarMenuButton
                    size="lg"
                    isActive={isProfileActive}
                    className={
                      isProfileActive
                        ? "bg-primary/10 font-medium text-primary hover:bg-primary/15 hover:text-primary"
                        : undefined
                    }
                    onClick={() => {
                      setDrawerOpen(false)
                      navigate("/settings/profile")
                    }}
                  >
                    <Avatar>
                      <AvatarFallback className="text-xs font-semibold">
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

            <div className="min-h-0 flex-1 overflow-y-auto overscroll-y-contain">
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
                              className={`h-9 ${
                                active
                                  ? "bg-primary/10 font-medium text-primary hover:bg-primary/15 hover:text-primary"
                                  : ""
                              }`}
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
            </div>

            <div className="shrink-0 border-t border-sidebar-border p-2 pb-[calc(0.5rem+var(--mobile-nav-safe-bottom))]">
              <div className="mb-2 grid grid-cols-2 gap-2">
                <Button
                  type="button"
                  variant="outline"
                  aria-label={t.controls.switchLanguage}
                  onClick={() => setLocale(locale === "vi" ? "en" : "vi")}
                >
                  <Languages data-icon="inline-start" />
                  <span className="font-mono text-xs uppercase">
                    {locale === "vi" ? "VI" : "EN"}
                  </span>
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  aria-label={t.controls.toggleTheme}
                  onClick={() => setTheme(isDark ? "light" : "dark")}
                >
                  {isDark ? <Sun /> : <Moon />}
                </Button>
              </div>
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
              {nodeVersion && (
                <p className="mt-2 text-center text-xs text-muted-foreground tabular-nums">
                  {t.appName} {nodeVersion.version}
                </p>
              )}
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
