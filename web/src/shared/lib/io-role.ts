import * as React from "react"
import {
  Activity,
  BellRing,
  CircleDot,
  Info,
  ListFilter,
  Power,
  SlidersHorizontal,
} from "lucide-react"
import { useI18n } from "@/i18n"

export const IO_ROLE_ICON: Record<string, React.ComponentType<{ className?: string }>> = {
  sensor: Activity,
  status: Info,
  alarm: BellRing,
  switch_control: Power,
  button_control: CircleDot,
  select_control: ListFilter,
  level_control: SlidersHorizontal,
}

export function useIORoleLabel() {
  const { t } = useI18n()
  return React.useCallback(
    (role?: string) => {
      if (!role) return ""
      const roles = t.operations.manage.ioRoles as Record<string, string>
      return roles[role] ?? role
    },
    [t.operations.manage.ioRoles]
  )
}
