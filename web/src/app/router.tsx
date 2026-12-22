import * as React from "react"
import { Loader2 } from "lucide-react"
import { BrowserRouter, Navigate, Outlet, Route, Routes } from "react-router"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { AppShell } from "@/layouts/app-shell"
import { getBasePath } from "@/shared/lib/base-path"
import { hasPermission } from "@/shared/lib/permissions"

const LoginPage = React.lazy(() =>
  import("@/features/auth/login-page").then((m) => ({ default: m.LoginPage }))
)
const AutomationsPage = React.lazy(() =>
  import("@/features/automations/automations-page").then((m) => ({ default: m.AutomationsPage }))
)
const AutomationUpsertPage = React.lazy(() =>
  import("@/features/automations/automation-upsert-page").then((m) => ({ default: m.AutomationUpsertPage }))
)
const SceneUpsertPage = React.lazy(() =>
  import("@/features/automations/scene-upsert-page").then((m) => ({ default: m.SceneUpsertPage }))
)
const ScenesPage = React.lazy(() =>
  import("@/features/automations/scenes-page").then((m) => ({ default: m.ScenesPage }))
)
const DeviceUpsertPage = React.lazy(() =>
  import("@/features/operations/device-upsert-page").then((m) => ({ default: m.DeviceUpsertPage }))
)
const DevicesPage = React.lazy(() =>
  import("@/features/operations/devices-page").then((m) => ({ default: m.DevicesPage }))
)
const OperationsPage = React.lazy(() =>
  import("@/features/operations/operations-page").then((m) => ({ default: m.OperationsPage }))
)
const ZonesPage = React.lazy(() =>
  import("@/features/operations/zones-page").then((m) => ({ default: m.ZonesPage }))
)
const OverviewPage = React.lazy(() =>
  import("@/features/overview/overview-page").then((m) => ({ default: m.OverviewPage }))
)
const SettingsBackupPage = React.lazy(() =>
  import("@/features/settings/settings-backup-page").then((m) => ({ default: m.SettingsBackupPage }))
)
const SettingsCatalogTypePage = React.lazy(() =>
  import("@/features/settings/settings-catalog-type-page").then((m) => ({ default: m.SettingsCatalogTypePage }))
)
const SettingsCloudPage = React.lazy(() =>
  import("@/features/settings/settings-cloud-page").then((m) => ({ default: m.SettingsCloudPage }))
)
const SettingsPage = React.lazy(() =>
  import("@/features/settings/settings-page").then((m) => ({ default: m.SettingsPage }))
)
const SettingsProfilePage = React.lazy(() =>
  import("@/features/settings/settings-profile-page").then((m) => ({ default: m.SettingsProfilePage }))
)
const SettingsRolesPage = React.lazy(() =>
  import("@/features/settings/settings-roles-page").then((m) => ({ default: m.SettingsRolesPage }))
)
const SettingsUsersPage = React.lazy(() =>
  import("@/features/settings/settings-users-page").then((m) => ({ default: m.SettingsUsersPage }))
)
const ControllerDetailPage = React.lazy(() =>
  import("@/features/system/controller-detail-page").then((m) => ({ default: m.ControllerDetailPage }))
)
const ControllersPage = React.lazy(() =>
  import("@/features/system/controllers-page").then((m) => ({ default: m.ControllersPage }))
)
const ActivityLogsPage = React.lazy(() =>
  import("@/features/system/logs-page").then((m) => ({ default: m.ActivityLogsPage }))
)
const LogsRedirectPage = React.lazy(() =>
  import("@/features/system/logs-page").then((m) => ({ default: m.LogsRedirectPage }))
)
const SystemLogsPage = React.lazy(() =>
  import("@/features/system/logs-page").then((m) => ({ default: m.SystemLogsPage }))
)

function RouteFallback() {
  return (
    <div className="flex min-h-[40vh] items-center justify-center">
      <Loader2 className="size-5 animate-spin text-muted-foreground" />
    </div>
  )
}

declare global {
  interface Window {
    __AE_SET_SPLASH_STATUS__?: (msg: string) => void
    __AE_HIDE_SPLASH__?: () => void
  }
}

function SessionGate() {
  const { isChecking } = useAuth()
  const { t } = useI18n()

  React.useEffect(() => {
    if (isChecking) {
      window.__AE_SET_SPLASH_STATUS__?.(t.session.checking)
      return
    }
    window.__AE_HIDE_SPLASH__?.()
  }, [isChecking, t.session.checking])

  if (isChecking) {
    if (document.getElementById("app-splash")) {
      return null
    }
    return (
      <div className="flex min-h-dvh items-center justify-center gap-2 bg-background text-sm text-muted-foreground">
        <Loader2 className="size-4 animate-spin" />
        <span>{t.session.checking}</span>
      </div>
    )
  }

  return <Outlet />
}

function ProtectedRoute() {
  const { user } = useAuth()
  return user ? <Outlet /> : <Navigate to="/login" replace />
}

function PublicOnlyRoute() {
  const { user } = useAuth()
  return user ? <Navigate to="/" replace /> : <Outlet />
}

function PermissionRoute({
  checks,
  fallback = "/settings/profile",
}: {
  checks: [string, "read" | "operate" | "manage"][]
  fallback?: string
}) {
  const { user } = useAuth()
  const perms = user?.role?.permissions
  const allowed = checks.some(([res, act]) => hasPermission(perms, res, act))
  return allowed ? <Outlet /> : <Navigate to={fallback} replace />
}

export function AppRouter() {
  const basename = getBasePath() || "/"
  return (
    <BrowserRouter basename={basename}>
      <React.Suspense fallback={<RouteFallback />}>
        <Routes>
        <Route element={<SessionGate />}>
          <Route element={<PublicOnlyRoute />}>
            <Route path="/login" element={<LoginPage />} />
          </Route>

          <Route element={<ProtectedRoute />}>
            <Route element={<AppShell />}>
              <Route element={<PermissionRoute checks={[["device", "read"], ["controller", "read"], ["zone", "read"], ["system", "read"]]} />}>
                <Route index element={<OverviewPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["device", "read"]]} />}>
                <Route path="operations" element={<OperationsPage />} />
                <Route path="devices" element={<DevicesPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["device", "manage"]]} fallback="/devices" />}>
                <Route path="devices/new" element={<DeviceUpsertPage />} />
                <Route path="devices/:deviceId" element={<DeviceUpsertPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["automation", "read"]]} />}>
                <Route path="automations" element={<AutomationsPage />} />
                <Route path="scenes" element={<ScenesPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["automation", "manage"]]} fallback="/automations" />}>
                <Route path="automations/new" element={<AutomationUpsertPage />} />
                <Route path="automations/:automationId" element={<AutomationUpsertPage />} />
                <Route path="scenes/new" element={<SceneUpsertPage />} />
                <Route path="scenes/:sceneId" element={<SceneUpsertPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["zone", "read"]]} />}>
                <Route path="zones" element={<ZonesPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["controller", "read"]]} />}>
                <Route path="controllers" element={<ControllersPage />} />
                <Route path="controllers/:controllerId" element={<ControllerDetailPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["system", "read"], ["automation", "read"]]} />}>
                <Route path="logs" element={<LogsRedirectPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["system", "read"]]} />}>
                <Route path="logs/system" element={<SystemLogsPage />} />
              </Route>
              <Route element={<PermissionRoute checks={[["automation", "read"]]} />}>
                <Route path="logs/activity" element={<ActivityLogsPage />} />
              </Route>
              <Route path="settings" element={<SettingsPage />}>
                <Route path="profile" element={<SettingsProfilePage />} />
                <Route element={<PermissionRoute checks={[["user", "read"]]} />}>
                  <Route path="users" element={<SettingsUsersPage />} />
                  <Route path="roles" element={<SettingsRolesPage />} />
                </Route>
                <Route element={<PermissionRoute checks={[["zone", "read"]]} />}>
                  <Route path="zone-types" element={<SettingsCatalogTypePage key="zone" kind="zone" />} />
                </Route>
                <Route element={<PermissionRoute checks={[["device", "read"]]} />}>
                  <Route path="device-types" element={<SettingsCatalogTypePage key="device" kind="device" />} />
                </Route>
                <Route element={<PermissionRoute checks={[["controller", "read"]]} />}>
                  <Route path="controller-types" element={<SettingsCatalogTypePage key="controller" kind="controller" />} />
                </Route>
                <Route element={<PermissionRoute checks={[["system", "read"]]} />}>
                  <Route path="cloud" element={<SettingsCloudPage />} />
                </Route>
                <Route element={<PermissionRoute checks={[["system", "manage"]]} />}>
                  <Route path="backup" element={<SettingsBackupPage />} />
                </Route>
              </Route>
            </Route>
          </Route>

          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
      </React.Suspense>
    </BrowserRouter>
  )
}
