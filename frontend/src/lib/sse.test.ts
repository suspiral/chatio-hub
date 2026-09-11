import { describe, expect, it } from 'vitest'
import { createSSEParser, type SSEFrame } from './sse'

describe('SSE 帧解析', () => {
  it('处理分包、CRLF、心跳和多行内容', () => {
    const events: SSEFrame[] = []
    const parse = createSSEParser((event) => events.push(event))
    parse(': ping\r\nevent: message.delta\r\nid: m1\r\nda')
    parse('ta:  第一行\r\ndata: 第二行\r\n\r')
    expect(events).toHaveLength(0)
    parse('\nevent: connected\ndata: {}\n\n')
    expect(events).toEqual([
      { event: 'message.delta', id: 'm1', data: ' 第一行\n第二行' },
      { event: 'connected', data: '{}' },
    ])
  })
  it('不把未完成事件或只有心跳的帧当成消息', () => {
    const events: SSEFrame[] = []
    const parse = createSSEParser((event) => events.push(event))
    parse(': ping\n\ndata: unfinished')
    expect(events).toHaveLength(0)
  })
})
