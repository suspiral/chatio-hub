export type Locale = "en" | "zh-CN"

export interface TranslationDict {
  [key: string]: string | TranslationDict
}

export interface Translations {
  en: TranslationDict
  "zh-CN": TranslationDict
}
