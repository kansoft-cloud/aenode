import * as React from "react"
import { ApiError } from "@/shared/lib/api-client"
import en from "./en.json"
import vi from "./vi.json"

export type Locale = "en" | "vi"
export type Translations = typeof en

const STORAGE_KEY = "ae_locale"
const DICTIONARIES: Record<Locale, Translations> = { en, vi }

function detectInitialLocale(): Locale {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (stored === "en" || stored === "vi") {
      return stored
    }
  } catch {
    // Ignore storage errors in restricted/incognito contexts
  }

  const browserLang = navigator.language?.toLowerCase() ?? ""
  return browserLang.startsWith("vi") ? "vi" : "en"
}

type I18nContextValue = {
  locale: Locale
  setLocale: (locale: Locale) => void
  t: Translations
  tError: (err: unknown) => string
  tErrorCode: (code?: string | null, fallback?: string | null) => string
}

export function translateErrorCode(
  t: Translations,
  code?: string | null,
  fallback?: string | null
): string {
  if (code) {
    const normalized = code.trim().toLowerCase()
    const translated = (t.errors as Record<string, string>)[normalized]
    if (translated) return translated
  }
  const fb = fallback?.trim()
  return fb || t.errors.unknown_error
}

export function translateError(t: Translations, err: unknown): string {
  if (err instanceof ApiError) {
    const code = err.code.trim().toLowerCase()
    const translated = (t.errors as Record<string, string>)[code]
    if (translated) return translated
  }
  return t.errors.unknown_error
}

const I18nContext = React.createContext<I18nContextValue | undefined>(undefined)

export function I18nProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = React.useState<Locale>(detectInitialLocale)

  const setLocale = React.useCallback((next: Locale) => {
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      // Ignore storage errors in restricted/incognito contexts
    }
    setLocaleState(next)
  }, [])

  React.useEffect(() => {
    document.documentElement.lang = locale
  }, [locale])

  const t = DICTIONARIES[locale]

  const tError = React.useCallback(
    (err: unknown) => translateError(t, err),
    [t]
  )

  const tErrorCode = React.useCallback(
    (code?: string | null, fallback?: string | null) =>
      translateErrorCode(t, code, fallback),
    [t]
  )

  const value = React.useMemo(
    () => ({
      locale,
      setLocale,
      t,
      tError,
      tErrorCode,
    }),
    [locale, setLocale, t, tError, tErrorCode]
  )

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n() {
  const ctx = React.useContext(I18nContext)
  if (!ctx) {
    throw new Error("useI18n must be used within I18nProvider")
  }
  return ctx
}
