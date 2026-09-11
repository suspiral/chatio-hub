// 预览页只接收站点标识，不接收管理员令牌或外观覆盖参数。
(async function () {
  const siteKey = new URLSearchParams(location.search).get('site_key') || 'site_demo'
  const status = document.getElementById('status')
  try {
    const response = await fetch('/api/widget/config?site_key=' + encodeURIComponent(siteKey))
    const data = await response.json()
    if (!response.ok || !data.success) throw new Error('配置读取失败')
    window.ChatioHub = { siteKey, apiBase: location.origin }
    const script = document.createElement('script')
    script.src = '/widget.js'
    script.onload = () => { status.textContent = '服务已连接，可打开客服。' }
    script.onerror = () => { status.textContent = '组件加载失败，请重新构建 Widget 后刷新。' }
    document.body.appendChild(script)
    window.addEventListener('message', (event) => {
      if (event.origin === location.origin && event.source === parent && event.data?.type === 'chatio:open') window.ChatioHub?.open?.()
    })
  } catch {
    status.textContent = '无法加载站点配置，请检查后端服务和站点标识后重新加载。'
  }
})()
