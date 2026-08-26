import type { ReactNode } from "react"
import { createContext, useCallback, useContext } from "react"
import type { TranslationDict } from "./types"
import zhCN from "./locales/zh-CN.json"

interface I18nContextValue {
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
  const t = useCallback(
    (key: string, vars?: Record<string, string | number>) => {
      const translation = getNestedValue(zhCN, key)
      return interpolate(translation, vars)
    },
    []
  )

  return <I18nContext.Provider value={{ t }}>{children}</I18nContext.Provider>
}

export function useTranslation() {
  const context = useContext(I18nContext)
  if (!context) {
    throw new Error("useTranslation must be used within I18nProvider")
  }
  return context
}
