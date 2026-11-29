import { describe, expect, it } from 'vitest'
import { type Message } from '@/lib/api'
import { mergeMessages, updateDrafts, type ConversationEvent } from './events'

const event = (type: string, sequence?: number): ConversationEvent => ({
  type,
  sequence,
  conversation_id: 'c1',
  stream_id: 's1',
  delta: '你好',
})
describe('会话事件与历史合并', () => {
  it('重复和乱序的增量不重复追加', () => {
    const first = updateDrafts({}, event('message.delta', 2))
    expect(updateDrafts(first, event('message.delta', 2))).toBe(first)
    expect(updateDrafts(first, event('message.delta', 1))).toBe(first)
    expect(updateDrafts(first, event('message.delta', 3)).s1.content).toBe(
      '你好你好'
    )
  })
  it('完成仅清理当前流，普通访客消息不清理流', () => {
    const drafts = {
      s1: { content: 'a', sequence: 1 },
      s2: { content: 'b', sequence: 1 },
    }
    expect(
      updateDrafts(drafts, { type: 'message', conversation_id: 'c1' })
    ).toBe(drafts)
    expect(updateDrafts(drafts, event('message.completed'))).toEqual({
      s2: drafts.s2,
    })
  })
  it('重试重置旧内容，失败保留内容', () => {
    const drafts = updateDrafts({}, event('message.delta', 1))
    expect(updateDrafts(drafts, event('message.failed', 0)).s1.failed).toBe(
      true
    )
    expect(updateDrafts(drafts, event('message.reset', 0))).toEqual({})
  })
  it('实时工具进度按 step_id 新增并原地更新状态', () => {
    const running = updateDrafts(
      {},
      {
        type: 'message.step',
        conversation_id: 'c1',
        stream_id: 's1',
        step: {
          step_id: 'step-1',
          tool_name: 'knowledge_search',
          title: '搜索知识库',
          status: 'running',
          summary: '正在检索相关资料…',
        },
      }
    )
    expect(running.s1.steps).toHaveLength(1)
    expect(running.s1.steps?.[0].status).toBe('running')

    const finished = updateDrafts(running, {
      type: 'message.step',
      conversation_id: 'c1',
      stream_id: 's1',
      step: {
        step_id: 'step-1',
        tool_name: 'knowledge_search',
        title: '搜索知识库',
        status: 'success',
        summary: '找到 3 条相关资料',
        duration_ms: 85,
      },
    })
    expect(finished.s1.steps).toHaveLength(1)
    expect(finished.s1.steps?.[0].status).toBe('success')
    expect(finished.s1.steps?.[0].duration_ms).toBe(85)
  })
  it('REST 和 SSE 使用消息 ID 去重，同时保留更早的历史', () => {
    const message = (id: string, content: string): Message => ({
      id,
      content,
      conversation_id: 'c1',
      sender_type: 'assistant',
      created_at: `2026-09-11T00:00:0${id}Z`,
    })
    expect(
      mergeMessages(
        [[message('2', '旧内容')], [message('1', '历史')]],
        [message('2', '最终内容')]
      ).map((item) => item.content)
    ).toEqual(['历史', '最终内容'])
  })
})
