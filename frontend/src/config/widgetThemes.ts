/**
 * Widget 风格预设配置
 * 3 种固定风格，用户只需选择一种即可
 */

export type ThemeStyle = 'tech' | 'professional' | 'minimal'

export interface ThemeConfig {
  id: ThemeStyle
  name: string
  nameCn: string
  description: string
  descriptionCn: string
  appearance: {
    launcher_type: string
    panel_layout: string
    size: number
    position: string
    background_style: string
    enable_rotation: boolean
    rotation_speed: number
    rotation_text: string
    icon_type: string
    icon_content: string
    primary_color: string
  }
}

export const WIDGET_THEMES: Record<ThemeStyle, ThemeConfig> = {
  // 风格 1：科技动感（默认）- 旋转文字环
  tech: {
    id: 'tech',
    name: 'Tech Dynamic',
    nameCn: '科技动感',
    description: 'Modern tech style with rotating text ring',
    descriptionCn: '现代科技风格，带旋转文字环',
    appearance: {
      launcher_type: 'wordmark-ring',
      panel_layout: 'popup',
      size: 60,
      position: 'bottom-right',
      background_style: 'solid',
      enable_rotation: true,
      rotation_speed: 0.5,
      rotation_text: 'CHATIOHUB • AI SUPPORT • ',
      icon_type: 'text',
      icon_content: 'AI',
      primary_color: '#0066FF',
    },
  },

  // 风格 2：专业简约（参考 Chatwoot/Zendesk）
  professional: {
    id: 'professional',
    name: 'Professional',
    nameCn: '专业简约',
    description: 'Clean and professional style for enterprise',
    descriptionCn: '简洁专业，适合企业服务',
    appearance: {
      launcher_type: 'circle',
      panel_layout: 'popup',
      size: 56,
      position: 'bottom-right',
      background_style: 'solid',
      enable_rotation: false,
      rotation_speed: 0,
      rotation_text: '',
      icon_type: 'preset',
      icon_content: 'chat',
      primary_color: '#0066FF',
    },
  },

  // 风格 3：轻量扁平（参考 Intercom）
  minimal: {
    id: 'minimal',
    name: 'Minimal Flat',
    nameCn: '轻量扁平',
    description: 'Flat design with text label',
    descriptionCn: '扁平化设计，带文字标签',
    appearance: {
      launcher_type: 'pill',
      panel_layout: 'popup',
      size: 48,
      position: 'bottom-right',
      background_style: 'solid',
      enable_rotation: false,
      rotation_speed: 0,
      rotation_text: '',
      icon_type: 'preset',
      icon_content: 'chat',
      primary_color: '#0066FF',
    },
  },
}

/**
 * 获取主题配置
 */
export function getThemeConfig(style: ThemeStyle): ThemeConfig {
  return WIDGET_THEMES[style]
}

/**
 * 获取所有主题列表
 */
export function getAllThemes(): ThemeConfig[] {
  return Object.values(WIDGET_THEMES)
}

/**
 * 默认主题
 */
export const DEFAULT_THEME: ThemeStyle = 'tech'

/**
 * 根据 appearance 配置识别主题
 * 通过特征字段匹配主题类型
 */
export function detectThemeFromAppearance(appearance: any): ThemeStyle {
  if (!appearance) return DEFAULT_THEME

  // 科技动感：wordmark-ring + 旋转动画
  if (appearance.launcher_type === 'wordmark-ring' && appearance.enable_rotation) {
    return 'tech'
  }

  // 专业简约：circle + 无旋转
  if (appearance.launcher_type === 'circle' && !appearance.enable_rotation) {
    return 'professional'
  }

  // 轻量扁平：pill
  if (appearance.launcher_type === 'pill') {
    return 'minimal'
  }

  // 默认
  return DEFAULT_THEME
}
