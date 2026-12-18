import type { LucideIcon } from "lucide-react"
import { useI18n } from "@/i18n"

interface PlaceholderPageProps {
  title: string
  icon: LucideIcon
}

export function PlaceholderPage({ title, icon: Icon }: PlaceholderPageProps) {
  const { t } = useI18n()

  return (
    <div className="flex min-h-[50vh] flex-col items-center justify-center rounded-xl border border-dashed bg-card/50 p-8 text-center">
      <div className="mb-3 flex size-11 items-center justify-center rounded-lg bg-muted text-muted-foreground">
        <Icon className="size-5" />
      </div>
      <h2 className="text-base font-semibold">{title}</h2>
      <p className="mt-1 text-sm text-muted-foreground">
        {t.placeholder.inProgress}
      </p>
    </div>
  )
}
