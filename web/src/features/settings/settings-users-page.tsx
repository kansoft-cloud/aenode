import { useI18n } from "@/i18n"
import { UsersRolesTab } from "./components/users-roles-tab"

export function SettingsUsersPage() {
  const { t } = useI18n()

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold tracking-tight">
        {t.settings.users.title}
      </h2>
      <UsersRolesTab section="users" />
    </div>
  )
}
