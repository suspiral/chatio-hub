import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from './api'
import { endSession, getToken, startSession } from './session'

afterEach(() => {
  vi.unstubAllGlobals()
  endSession()
})
describe('管理员 API', () => {
  it('令牌仅发送在头部，解开业务响应', async () => {
    startSession('test-only-token')
    const fetch = vi
      .fn()
      .mockResolvedValue(
        new Response(JSON.stringify({ success: true, data: { total: 3 } }))
      )
    vi.stubGlobal('fetch', fetch)
    expect(await api('/conversations')).toEqual({ total: 3 })
    expect(fetch.mock.calls[0][0]).toBe('/api/admin/conversations')
    expect(fetch.mock.calls[0][1].headers['X-Admin-Token']).toBe(
      'test-only-token'
    )
  })
  it('鉴权失败清除凭据，非鉴权错误不退出', async () => {
    startSession('test-only-token')
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('{}', { status: 403 }))
    )
    await expect(api('/conversations')).rejects.toThrow('管理员令牌无效')
    expect(getToken()).toBe('')
    startSession('test-only-token')
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          new Response(
            JSON.stringify({
              success: false,
              error: { message: '暂时不可用' },
            }),
            { status: 500 }
          )
        )
    )
    await expect(api('/conversations')).rejects.toThrow('暂时不可用')
    expect(getToken()).toBe('test-only-token')
  })
  it('拒绝 HTML 和伪成功响应', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('<html>Vite</html>'))
    )
    await expect(api('/conversations')).rejects.toThrow('服务响应格式错误')
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(new Response(JSON.stringify({ success: false })))
    )
    await expect(api('/conversations')).rejects.toThrow('操作失败')
  })
})
