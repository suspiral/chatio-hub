import { useEffect, useState } from "react"
import { Bot, CircleHelp, Headphones, MessageCircle, Palette, Save, Sparkles } from "lucide-react"
import { api, WidgetSettings as IWidgetSettings, WidgetAppearance } from "@/api"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

const ICON_OPTIONS = [
  { key: "chat", label: "Chat", Icon: MessageCircle },
  { key: "bot", label: "Bot", Icon: Bot },
  { key: "headset", label: "Support", Icon: Headphones },
  { key: "sparkles", label: "AI", Icon: Sparkles },
  { key: "help", label: "Help", Icon: CircleHelp },
]

export function WidgetSettings() {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<IWidgetSettings | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadSettings()
  }, [])

  async function loadSettings() {
    try {
      const result = await api.getWidgetSettings(ADMIN_TOKEN())
      setSettings(result)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function saveSettings() {
    if (!settings) return
    setLoading(true)
    try {
      await api.updateWidgetSettings(ADMIN_TOKEN(), settings)
      await loadSettings()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  function updateAppearance(updates: Partial<WidgetAppearance>) {
    if (!settings) return
    setSettings({
      ...settings,
      appearance: { ...settings.appearance!, ...updates },
    })
  }

  if (!settings || !settings.appearance) return <p className="text-center text-sm text-slate-500">Loading...</p>

  const app = settings.appearance

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">Widget Configuration</h2>
        <p className="mt-1 text-sm text-slate-600">Customize widget appearance and behavior</p>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <div className="space-y-6">
          <div className="rounded-lg border border-slate-200 bg-white p-5">
            <div className="flex items-center gap-2 pb-4 border-b border-slate-200">
              <Palette className="h-5 w-5 text-slate-500" />
              <h3 className="font-semibold text-slate-950">Appearance</h3>
            </div>

            <div className="mt-4 space-y-4">
              <div>
                <label className="text-sm font-medium text-slate-700">Launcher Type</label>
                <select
                  value={app.launcher_type}
                  onChange={(e) => updateAppearance({ launcher_type: e.target.value })}
                  className="mt-1 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                >
                  <option value="pill">Pill Button</option>
                  <option value="circle">Circle Button</option>
                  <option value="bubble">Chat Bubble</option>
                  <option value="wordmark-ring">Wordmark Ring</option>
                </select>
              </div>

              <div>
                <label className="text-sm font-medium text-slate-700">Panel Layout</label>
                <select
                  value={app.panel_layout || "popup"}
                  onChange={(e) => updateAppearance({ panel_layout: e.target.value })}
                  className="mt-1 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                >
                  <option value="popup">Popup (floating)</option>
                  <option value="sidebar">Sidebar (docked)</option>
                  <option value="fullscreen">Fullscreen (mobile)</option>
                </select>
              </div>

              <div>
                <label className="text-sm font-medium text-slate-700">Size (px)</label>
                <Input type="number" value={app.size} onChange={(e) => updateAppearance({ size: Number(e.target.value) })} className="mt-1" min={48} max={150} />
              </div>

              <div>
                <label className="text-sm font-medium text-slate-700">Position</label>
                <select
                  value={app.position}
                  onChange={(e) => updateAppearance({ position: e.target.value })}
                  className="mt-1 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                >
                  <option value="bottom-right">Bottom Right</option>
                  <option value="bottom-left">Bottom Left</option>
                </select>
              </div>

              <div>
                <label className="text-sm font-medium text-slate-700">Background Style</label>
                <select
                  value={app.background_style}
                  onChange={(e) => updateAppearance({ background_style: e.target.value })}
                  className="mt-1 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                >
                  <option value="solid">Solid</option>
                  <option value="translucent">Translucent</option>
                  <option value="transparent">Transparent</option>
                </select>
              </div>

              <div>
                <label className="text-sm font-medium text-slate-700">Primary Color</label>
                <div className="mt-1 flex gap-2">
                  <Input type="color" value={app.primary_color} onChange={(e) => updateAppearance({ primary_color: e.target.value })} className="w-20" />
                  <Input value={app.primary_color} onChange={(e) => updateAppearance({ primary_color: e.target.value })} className="flex-1" />
                </div>
              </div>
            </div>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white p-5">
            <h3 className="font-semibold text-slate-950 pb-4 border-b border-slate-200">Rotation</h3>
            <div className="mt-4 space-y-4">
              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={app.enable_rotation}
                  onChange={(e) => updateAppearance({ enable_rotation: e.target.checked })}
                  className="h-4 w-4 rounded border-slate-300"
                />
                <label className="text-sm font-medium text-slate-700">Enable Scroll Rotation</label>
              </div>

              {app.enable_rotation && (
                <>
                  <div>
                    <label className="text-sm font-medium text-slate-700">Rotation Speed</label>
                    <Input
                      type="number"
                      value={app.rotation_speed}
                      onChange={(e) => updateAppearance({ rotation_speed: Number(e.target.value) })}
                      className="mt-1"
                      min={0.1}
                      max={2}
                      step={0.1}
                    />
                  </div>
                  <div>
                    <label className="text-sm font-medium text-slate-700">Rotation Text</label>
                    <Input value={app.rotation_text} onChange={(e) => updateAppearance({ rotation_text: e.target.value })} className="mt-1" placeholder="AI • SUPPORT • CHAT" />
                  </div>
                </>
              )}
            </div>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white p-5">
            <h3 className="font-semibold text-slate-950 pb-4 border-b border-slate-200">Icon</h3>
            <div className="mt-4 space-y-4">
              <div>
                <label className="text-sm font-medium text-slate-700">Icon Type</label>
                <select
                  value={app.icon_type || "text"}
                  onChange={(e) => {
                    const iconType = e.target.value
                    updateAppearance({
                      icon_type: iconType,
                      icon_content: iconType === "preset" ? "chat" : "AI",
                    })
                  }}
                  className="mt-1 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                >
                  <option value="preset">Built-in Icon</option>
                  <option value="text">Text Mark</option>
                </select>
              </div>

              {(app.icon_type || "text") === "preset" ? (
                <div>
                  <label className="text-sm font-medium text-slate-700">Built-in Icon</label>
                  <div className="mt-2 grid grid-cols-5 gap-2">
                    {ICON_OPTIONS.map(({ key, label, Icon }) => (
                      <button
                        key={key}
                        type="button"
                        title={label}
                        aria-label={label}
                        onClick={() => updateAppearance({ icon_content: key })}
                        className={`flex aspect-square items-center justify-center rounded-md border transition-colors ${
                          app.icon_content === key
                            ? "border-slate-950 bg-slate-950 text-white"
                            : "border-slate-200 bg-white text-slate-700 hover:border-slate-400"
                        }`}
                      >
                        <Icon className="h-5 w-5" />
                      </button>
                    ))}
                  </div>
                </div>
              ) : (
                <div>
                  <label className="text-sm font-medium text-slate-700">Icon Text (1-4 characters)</label>
                  <Input value={app.icon_content || ""} onChange={(e) => updateAppearance({ icon_content: e.target.value })} className="mt-1" placeholder="AI" maxLength={4} />
                </div>
              )}

              <div className="rounded-md bg-slate-50 px-3 py-2 text-xs leading-5 text-slate-500">
                Use Transparent background with Wordmark Ring when you want only the ring text plus a bare icon/text in the center.
              </div>
            </div>
          </div>

          <Button onClick={saveSettings} disabled={loading} className="w-full">
            <Save className="h-4 w-4" />
            Save Configuration
          </Button>
        </div>

        <div className="rounded-lg border border-slate-200 bg-white p-6">
          <h3 className="font-semibold text-slate-950 mb-4">Live Preview</h3>
          <div className="relative aspect-video rounded-lg bg-gradient-to-br from-purple-50 to-blue-50 overflow-hidden">
            <WidgetPreview appearance={app} />
          </div>
          <p className="mt-3 text-xs text-slate-500">Preview shows launcher appearance (rotation effect not shown)</p>
        </div>
      </div>
    </div>
  )
}

function WidgetPreview({ appearance }: { appearance: WidgetAppearance }) {
  const isWordmark = appearance.launcher_type === "wordmark-ring"
  const isPill = appearance.launcher_type === "pill"
  const isBubble = appearance.launcher_type === "bubble"
  const isTransparent = appearance.background_style === "transparent"
  const buttonBg = isTransparent
    ? "transparent"
    : appearance.background_style === "translucent"
      ? `${appearance.primary_color}cc`
      : appearance.primary_color

  const renderIcon = () => {
    if (appearance.icon_type === "preset") {
      const option = ICON_OPTIONS.find((item) => item.key === appearance.icon_content) || ICON_OPTIONS[0]
      const Icon = option.Icon
      return <Icon className="h-[58%] w-[58%]" strokeWidth={2.25} />
    }
    return <span>{appearance.icon_content || "AI"}</span>
  }

  return (
    <div
      className="absolute bottom-4 right-4"
      style={{
        left: appearance.position === "bottom-left" ? "16px" : "auto",
        right: appearance.position === "bottom-right" ? "16px" : "auto",
      }}
    >
      {isWordmark ? (
        <div
          className="relative flex items-center justify-center"
          style={{
            width: `${appearance.size}px`,
            height: `${appearance.size}px`,
          }}
        >
          <div
            className="absolute inset-0 flex items-center justify-center"
            style={{ fontSize: `${appearance.size * 0.08}px`, color: appearance.primary_color }}
          >
            <svg viewBox={`0 0 ${appearance.size} ${appearance.size}`} width={appearance.size} height={appearance.size}>
              <defs>
                <path id="circle-path" d={`M ${appearance.size / 2},${appearance.size / 2} m -${appearance.size * 0.42},0 a ${appearance.size * 0.42},${appearance.size * 0.42} 0 1,1 ${appearance.size * 0.84},0 a ${appearance.size * 0.42},${appearance.size * 0.42} 0 1,1 -${appearance.size * 0.84},0`} />
              </defs>
              <text style={{ fill: appearance.primary_color, fontSize: `${appearance.size * 0.08}px`, fontWeight: 800 }}>
                <textPath href="#circle-path">{appearance.rotation_text || "AI • SUPPORT • CHAT"}</textPath>
              </text>
            </svg>
          </div>
          <div
            className="relative z-10 flex items-center justify-center rounded-full shadow-lg"
            style={{
              width: `${appearance.size * 0.6}px`,
              height: `${appearance.size * 0.6}px`,
              background: isTransparent ? "transparent" : appearance.background_style === "translucent" ? `${appearance.primary_color}cc` : appearance.primary_color,
              color: isTransparent ? appearance.primary_color : "#fff",
              boxShadow: isTransparent ? "none" : undefined,
              border: isTransparent ? "0" : undefined,
              fontSize: `${appearance.size * 0.16}px`,
              fontWeight: 800,
            }}
          >
            {renderIcon()}
          </div>
        </div>
      ) : (
        <div className="relative">
          <button
            className="rounded-full shadow-lg font-bold flex items-center justify-center"
            style={{
              width: isPill || isBubble ? "auto" : `${appearance.size}px`,
              height: `${appearance.size}px`,
              minWidth: isPill || isBubble ? `${appearance.size * 2}px` : `${appearance.size}px`,
              paddingLeft: isPill || isBubble ? `${appearance.size * 0.4}px` : 0,
              paddingRight: isPill || isBubble ? `${appearance.size * 0.4}px` : 0,
              background: buttonBg,
              color: isTransparent ? appearance.primary_color : "#fff",
              boxShadow: isTransparent ? "none" : undefined,
              fontSize: `${appearance.size * 0.3}px`,
            }}
          >
            {renderIcon()}
          </button>
          {isBubble && !isTransparent && (
            <div
              className="absolute h-3 w-3"
              style={{
                right: `${appearance.size * 0.35}px`,
                bottom: "-5px",
                background: buttonBg,
                borderRadius: "0 0 50% 50%",
              }}
            />
          )}
        </div>
      )}
    </div>
  )
}

