import { useEffect, useState } from "react"
import { Check, Save } from "lucide-react"
import { api, WidgetSettings as IWidgetSettings } from "@/api"
import { Button } from "@/components/ui/button"
import { useTranslation } from "@/i18n"
import { getAllThemes, getThemeConfig, ThemeStyle, DEFAULT_THEME, detectThemeFromAppearance } from "@/config/widgetThemes"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function WidgetSettings() {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<IWidgetSettings | null>(null)
  const [selectedTheme, setSelectedTheme] = useState<ThemeStyle>(DEFAULT_THEME)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>("")
  const themes = getAllThemes()

  useEffect(() => {
    loadSettings()
  }, [])

  async function loadSettings() {
    try {
      const result = await api.getWidgetSettings(ADMIN_TOKEN())
      setSettings(result)
      // 根据 appearance 识别当前主题
      const detectedTheme = detectThemeFromAppearance(result.appearance)
      setSelectedTheme(detectedTheme)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function saveSettings() {
    if (!settings) return
    setLoading(true)
    setError("")
    try {
      const themeConfig = getThemeConfig(selectedTheme)
      const updatedSettings = {
        ...settings,
        appearance: {
          ...settings.appearance!,
          ...themeConfig.appearance,
        },
      }
      await api.updateWidgetSettings(ADMIN_TOKEN(), updatedSettings)
      await loadSettings()
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "保存失败"
      console.error(t("errors.saveFailed"), error)
      setError(errorMessage)
    } finally {
      setLoading(false)
    }
  }

  if (!settings || !settings.appearance) return <p className="text-center text-sm text-slate-500">Loading...</p>

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">Widget 风格设置</h2>
        <p className="mt-1 text-sm text-slate-600">选择一个预设风格，无需复杂配置</p>
      </div>

      {/* 风格选择卡片 */}
      <div className="grid gap-4 md:grid-cols-3">
        {themes.map((theme) => {
          const isSelected = selectedTheme === theme.id
          return (
            <button
              key={theme.id}
              onClick={() => {
                setSelectedTheme(theme.id)
                setError("") // 清除错误
              }}
              className={`
                relative rounded-lg border-2 p-5 text-left transition-all
                ${isSelected
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-slate-200 bg-white hover:border-slate-300'
                }
              `}
            >
              {/* 选中标记 */}
              {isSelected && (
                <div className="absolute top-3 right-3 flex h-6 w-6 items-center justify-center rounded-full bg-blue-500">
                  <Check className="h-4 w-4 text-white" />
                </div>
              )}

              {/* 风格预览 */}
              <div className="mb-4 flex h-24 items-center justify-center bg-gradient-to-br from-slate-50 to-slate-100 rounded-md">
                {renderThemePreview(theme.id)}
              </div>

              {/* 风格信息 */}
              <h3 className="font-semibold text-slate-950">{theme.nameCn}</h3>
              <p className="mt-1 text-sm text-slate-600">{theme.descriptionCn}</p>
            </button>
          )
        })}
      </div>

      {/* 错误提示 */}
      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-4">
          <p className="text-sm text-red-800">
            <strong>保存失败：</strong>{error}
          </p>
        </div>
      )}

      {/* 保存按钮 */}
      <div className="flex justify-end">
        <Button onClick={saveSettings} disabled={loading}>
          <Save className="h-4 w-4" />
          {loading ? "保存中..." : "保存设置"}
        </Button>
      </div>
    </div>
  )
}

/**
 * 渲染风格预览
 */
function renderThemePreview(style: ThemeStyle) {
  const theme = getThemeConfig(style)

  if (style === 'tech') {
    // 科技动感 - 旋转光圈
    return (
      <div className="relative">
        <div
          className="flex items-center justify-center rounded-full bg-gradient-to-br from-blue-500 to-cyan-500 shadow-lg"
          style={{ width: '48px', height: '48px' }}
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" className="text-white">
            <path d="M12 2L15.09 8.26L22 9.27L17 14.14L18.18 21.02L12 17.77L5.82 21.02L7 14.14L2 9.27L8.91 8.26L12 2Z" fill="currentColor"/>
          </svg>
        </div>
        <div className="absolute inset-0 rounded-full border-2 border-blue-400 animate-spin" style={{ animationDuration: '3s' }} />
      </div>
    )
  }

  if (style === 'professional') {
    // 专业简约 - 纯色圆形
    return (
      <div
        className="flex items-center justify-center rounded-full bg-blue-600 shadow-md"
        style={{ width: '48px', height: '48px' }}
      >
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" className="text-white">
          <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
        </svg>
      </div>
    )
  }

  if (style === 'minimal') {
    // 轻量扁平 - 图标 + 文字标签
    return (
      <div
        className="flex items-center gap-2 rounded-full bg-blue-600 px-4 shadow-sm"
        style={{ height: '40px' }}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" className="text-white" stroke="currentColor" strokeWidth="2">
          <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" strokeLinecap="round" strokeLinejoin="round"/>
        </svg>
        <span className="text-sm font-medium text-white">联系我们</span>
      </div>
    )
  }

  return null
}
