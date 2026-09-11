export type SSEFrame = { event: string; id?: string; data: string }

// 支持分包、CRLF、多行 data 和心跳注释，不破坏 data 中的空白。
export function createSSEParser(emit: (frame: SSEFrame) => void) {
  let buffer = ''
  let frame: SSEFrame = { event: 'message', data: '' }
  const data: string[] = []
  return (text: string) => {
    buffer += text
    let end: number
    while ((end = buffer.indexOf('\n')) !== -1) {
      const line = buffer.slice(0, end).replace(/\r$/, '')
      buffer = buffer.slice(end + 1)
      if (!line) {
        if (data.length) emit({ ...frame, data: data.join('\n') })
        frame = { event: 'message', data: '' }
        data.length = 0
        continue
      }
      if (line.startsWith(':')) continue
      const colon = line.indexOf(':')
      const field = colon < 0 ? line : line.slice(0, colon)
      const value = colon < 0 ? '' : line.slice(colon + 1).replace(/^ /, '')
      if (field === 'event') frame.event = value
      if (field === 'id' && !value.includes('\0')) frame.id = value
      if (field === 'data') data.push(value)
    }
  }
}
