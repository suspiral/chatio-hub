// 界面偏好使用 Cookie 保存；不用于保存管理员令牌。
const DEFAULT_MAX_AGE = 60 * 60 * 24 * 7

export function getCookie(name: string): string | undefined {
  if (typeof document === 'undefined') return undefined
  const prefix = encodeURIComponent(name) + '='
  const entry = document.cookie.split('; ').find(value => value.startsWith(prefix))
  if (!entry) return undefined
  try {
    return decodeURIComponent(entry.slice(prefix.length))
  } catch {
    return undefined
  }
}

export function setCookie(name: string, value: string, maxAge = DEFAULT_MAX_AGE): void {
  if (typeof document === 'undefined') return
  document.cookie = `${encodeURIComponent(name)}=${encodeURIComponent(value)}; path=/; max-age=${maxAge}; SameSite=Lax`
}

export function removeCookie(name: string): void {
  setCookie(name, '', 0)
}
