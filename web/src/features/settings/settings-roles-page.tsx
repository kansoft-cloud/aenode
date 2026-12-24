import { useI18n } from "@/i18n"
import { UsersRolesTab } from "./components/users-roles-tab"

export function SettingsRolesPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h2 className="hidden text-lg font-semibold tracking-tight md:block">
        {t.settings.roles.title}
      </h2>
      <UsersRolesTab section="roles" />
    </div>
  )
}
