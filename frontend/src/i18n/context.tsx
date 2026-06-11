import type { ReactNode } from "react"
import { createContext, useCallback, useContext, useEffect, useState } from "react"
import type { Locale, TranslationDict } from "./types"
import en from "./locales/en.json"
import zhCN from "./locales/zh-CN.json"

const locales: Record<Locale, TranslationDict> = {
  en,
  "zh-CN": zhCN,
}

interface I18nContextValue {
  locale: Locale
  setLocale: (locale: Locale) => void
  t: (key: string, vars?: Record<string, string | number>) => string
}

const I18nContext = createContext<I18nContextValue | null>(null)

function getNestedValue(obj: TranslationDict, path: string): string {
  const keys = path.split(".")
  let current: string | TranslationDict = obj
  for (const key of keys) {
    if (typeof current === "object" && key in current) {
      current = current[key]
    } else {
      return path
    }
  }
  return typeof current === "string" ? current : path
}

function interpolate(text: string, vars?: Record<string, string | number>): string {
  if (!vars) return text
  return text.replace(/\{(\w+)\}/g, (_, key) => String(vars[key] ?? `{${key}}`))
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(() => {
    const stored = localStorage.getItem("chatio_locale")
    return (stored === "en" || stored === "zh-CN" ? stored : "en") as Locale
  })

  const setLocale = useCallback((newLocale: Locale) => {
    setLocaleState(newLocale)
    localStorage.setItem("chatio_locale", newLocale)
  }, [])

  const t = useCallback(
    (key: string, vars?: Record<string, string | number>) => {
      const translation = getNestedValue(locales[locale], key)
      return interpolate(translation, vars)
    },
    [locale]
  )

  return <I18nContext.Provider value={{ locale, setLocale, t }}>{children}</I18nContext.Provider>
}

export function useTranslation() {
  const context = useContext(I18nContext)
  if (!context) {
    throw new Error("useTranslation must be used within I18nProvider")
  }
  return context
}
