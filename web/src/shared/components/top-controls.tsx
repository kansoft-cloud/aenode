import { Moon, Sun } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useTheme } from "@/components/theme-provider"
import { useI18n } from "@/i18n"

export function TopControls() {
  const { theme, setTheme } = useTheme()
  const { locale, setLocale, t } = useI18n()

  const isDark =
    theme === "dark" ||
    (theme === "system" &&
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches)

  return (
    <div className="flex items-center gap-1">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onClick={() => setLocale(locale === "vi" ? "en" : "vi")}
        aria-label={t.controls.switchLanguage}
        className="h-9 px-2.5 font-mono text-xs uppercase"
      >
        {locale === "vi" ? "VI" : "EN"}
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        onClick={() => setTheme(isDark ? "light" : "dark")}
        aria-label={t.controls.toggleTheme}
      >
        {isDark ? <Sun className="size-4" /> : <Moon className="size-4" />}
      </Button>
    </div>
  )
}
