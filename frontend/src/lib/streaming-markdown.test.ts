import { describe, expect, it } from 'vitest'
import {
  repairIncompleteMarkdown,
  splitMarkdownBlocks,
} from './streaming-markdown'

describe('流式 Markdown 预处理与分块', () => {
  it('未闭合的围栏代码块自动补齐闭合围栏且不篡改代码内容', () => {
    const input = '示例代码：\n\n```go\nfunc main() {\n\tfmt.Println("**keep")'
    expect(repairIncompleteMarkdown(input)).toBe(`${input}\n\`\`\``)
  })

  it('未闭合行内加粗、删除线与行内代码在有内容时临时补齐', () => {
    expect(repairIncompleteMarkdown('这是 **重点内容')).toBe('这是 **重点内容**')
    expect(repairIncompleteMarkdown('请执行 `docker compose up')).toBe(
      '请执行 `docker compose up`'
    )
    expect(repairIncompleteMarkdown('旧方案 ~~已废弃')).toBe('旧方案 ~~已废弃~~')
  })

  it('孤立的末尾 ** 不补全，避免变成水平分割线', () => {
    expect(repairIncompleteMarkdown('第一行\n\n**')).toBe('第一行\n\n**')
    expect(repairIncompleteMarkdown('说明 **  ')).toBe('说明 **  ')
  })

  it('末尾半截链接暂按纯文字渲染，不影响已闭合链接', () => {
    expect(
      repairIncompleteMarkdown('详见 [官方指南](https://example.com) 与 [部署手册](https://exa')
    ).toBe('详见 [官方指南](https://example.com) 与 部署手册')
  })

  it('分块后流式推进只改变末尾块，前序已完成块保持稳定', () => {
    const step1 = splitMarkdownBlocks('# 标题\n\n第一段已完成。\n\n第二段正')
    const step2 = splitMarkdownBlocks(
      '# 标题\n\n第一段已完成。\n\n第二段正在持续输出中'
    )
    expect(step1).toHaveLength(3)
    expect(step2).toHaveLength(3)
    expect(step2[0]).toBe(step1[0])
    expect(step2[1]).toBe(step1[1])
    expect(step2[2]).not.toBe(step1[2])
  })
})
