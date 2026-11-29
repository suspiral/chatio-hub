import { marked } from 'marked'

/**
 * 针对 SSE 流式输出中的未闭合 Markdown 语法做临时补全（仅用于渲染展示，不修改原始文本）。
 * - 未闭合的围栏代码块（``` / ~~~）：在末尾临时补齐闭合围栏，让代码从第一行就按代码块渲染。
 * - 非代码块末尾的半截链接（[文字](https://...）：暂以纯文字展示，避免露出残缺 URL 或产生无效点击。
 * - 非代码块最后一段中未闭合的行内代码（`）、加粗（**）、删除线（~~）：
 *   仅在标记后已有实际内容时临时补齐闭合符，避免孤立的 ** 被补成 **** 渲染为水平分割线。
 */
export function repairIncompleteMarkdown(source: string): string {
  const text = String(source || '')
  if (!text) return ''

  // 1. 扫描围栏代码块状态
  const lines = text.split('\n')
  let inFence = false
  let fenceChar = ''
  let fenceLen = 0
  let lastBlockStartLine = 0

  for (let i = 0; i < lines.length; i++) {
    const trimmed = lines[i].trimStart()
    if (!inFence) {
      const openMatch = trimmed.match(/^(`{3,}|~{3,})/)
      if (openMatch) {
        inFence = true
        fenceChar = openMatch[1][0]
        fenceLen = openMatch[1].length
        continue
      }
      if (trimmed === '') {
        lastBlockStartLine = i + 1
      }
    } else {
      const closeRe = new RegExp(`^${fenceChar}{${fenceLen},}\\s*$`)
      if (closeRe.test(trimmed)) {
        inFence = false
        fenceChar = ''
        fenceLen = 0
        lastBlockStartLine = i + 1
      }
    }
  }

  // 处于未闭合围栏代码块内：补上闭合围栏即可，不对代码正文做行内补全
  if (inFence) {
    return `${text}\n${fenceChar.repeat(fenceLen)}`
  }

  if (lastBlockStartLine >= lines.length) {
    return text
  }

  const prefix =
    lastBlockStartLine > 0
      ? `${lines.slice(0, lastBlockStartLine).join('\n')}\n`
      : ''
  let tail = lines.slice(lastBlockStartLine).join('\n')

  // 2. 处理末尾半截链接/图片，如 [文档](https://exa 或 ![图](https://
  tail = tail.replace(/!?\[([^\]\n]+)\]\([^)\n]*$/, '$1')

  // 3. 统计未转义的单个行内反引号
  let inInlineCode = false
  for (let i = 0; i < tail.length; i++) {
    if (tail[i] === '\\') {
      i++
      continue
    }
    if (tail[i] === '`') {
      inInlineCode = !inInlineCode
    }
  }
  if (inInlineCode) {
    // 只有反引号后面有实际字符时才补齐，避免末尾单个 ` 闪烁
    if (!tail.endsWith('`')) {
      return prefix + tail + '`'
    }
    return prefix + tail
  }

  // 4. 在排除已闭合行内代码后的文本中检查未闭合 ** 和 ~~
  const stripped = tail.replace(/`[^`]*`/g, '')
  tail = closeTrailingInlineMarker(tail, stripped, '**')
  tail = closeTrailingInlineMarker(tail, stripped, '~~')

  return prefix + tail
}

function closeTrailingInlineMarker(
  tail: string,
  stripped: string,
  marker: '**' | '~~'
): string {
  const escaped = marker.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const matches = stripped.match(new RegExp(escaped, 'g'))
  if (!matches || matches.length % 2 === 0) {
    return tail
  }
  const lastIdx = tail.lastIndexOf(marker)
  if (lastIdx < 0) return tail
  const after = tail.slice(lastIdx + marker.length)
  // 只有标记后已有非空文本才补全闭合符，防止孤立 ** 被补成 **** 变成 <hr>
  if (!after.trim()) {
    return tail
  }
  return tail + marker
}

/**
 * 使用 marked.lexer 将 Markdown 拆分为顶层块（段落、标题、代码块、列表、表格等），
 * 便于流式渲染时冻结已完成块、仅重算最后一个增长块。
 */
export function splitMarkdownBlocks(source: string): string[] {
  const text = String(source || '')
  if (!text.trim()) return []

  const tokens = marked.lexer(text, { gfm: true, breaks: true })
  const blocks: string[] = []
  for (const token of tokens) {
    if (token.type === 'space') continue
    if (token.raw && token.raw.trim()) {
      blocks.push(token.raw)
    }
  }
  return blocks
}
