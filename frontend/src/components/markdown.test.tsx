import { describe, expect, it } from 'vitest'
import { render } from 'vitest-browser-react'
import { Markdown } from './markdown'

describe('安全 Markdown', () => {
  it('保留标题、表格和链接结构', async () => {
    const view = await render(<Markdown>{'# 标题\n\n| 项目 | 值 |\n| --- | --- |\n| 数量 | 3 |\n\n[来源](https://example.com)'}</Markdown>)
    await expect.element(view.getByRole('heading', { name: '标题' })).toBeVisible()
    await expect.element(view.getByRole('table')).toBeVisible()
    await expect.element(view.getByRole('link', { name: '来源' })).toHaveAttribute('rel', 'noopener noreferrer')
  })
  it('不执行 HTML、不加载图片、不允许脚本 URL', async () => {
    await render(<Markdown>{'<img src=x onerror=alert(1)>\n\n![外部图片](https://example.com/tracker.png)\n\n[危险](javascript:alert%281%29)'}</Markdown>)
    expect(document.querySelector('img[src="x"]')).toBeNull()
    expect(document.querySelector('img[src*="tracker"]')).toBeNull()
    expect(document.querySelector('a[href^="javascript:"]')).toBeNull()
  })
})
