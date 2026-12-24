import {
  Cloud,
  Cpu,
  HardDriveDownload,
  MapPin,
  Router,
  Server,
  Shield,
  Smartphone,
  User,
  Users,
  type LucideIcon,
} from "lucide-react"
import type { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"

export interface SettingsNavItem {
  to: string
  label: string
  icon: LucideIcon
}

export interface SettingsNavGroup {
  key: string
  label: string
  items: SettingsNavItem[]
}

export function getSettingsNavGroups(
  perms: Record<string, string> | undefined,
  t: ReturnType<typeof useI18n>["t"],
  options?: { includeProfile?: boolean }
): SettingsNavGroup[] {
  const includeProfile = options?.includeProfile !== false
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
        ...(includeProfile
          ? [
              {
                to: "/settings/profile",
                label: t.settings.tabs.account,
                icon: User,
              },
            ]
          : []),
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
        ...(canSeeCloud
          ? [
              {
                to: "/settings/system",
                label: t.settings.tabs.system,
                icon: Server,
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
  ]

  return groups.filter((group) => group.items.length > 0)
}
