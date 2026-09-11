import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

// 不解析原始 HTML；限制外部资源，避免消息触发第三方图片请求。
export function Markdown({ children }: { children: string }) {
  return (
    <div className='min-w-0 space-y-3 text-sm leading-7 break-words [&_blockquote]:border-l-2 [&_blockquote]:pl-3 [&_h1]:text-xl [&_h1]:font-semibold [&_h2]:text-lg [&_h2]:font-semibold [&_h3]:font-semibold [&_li]:ml-5 [&_ol]:list-decimal [&_p]:whitespace-pre-wrap [&_pre]:max-w-full [&_pre]:overflow-x-auto [&_pre]:rounded-md [&_pre]:bg-muted [&_pre]:p-3 [&_ul]:list-disc'>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a: ({ href, children }) => (
            <a
              href={href}
              target='_blank'
              rel='noopener noreferrer'
              className='underline underline-offset-4'
            >
              {children}
            </a>
          ),
          img: ({ alt }) => <span>[图片：{alt || '未加载'}]</span>,
          pre: ({ children }) => (
            <pre className='text-foreground'>{children}</pre>
          ),
          table: ({ children }) => (
            <div className='max-w-full overflow-x-auto'>
              <table className='w-full min-w-[30rem] border-collapse text-left [&_td]:border [&_td]:px-3 [&_td]:py-2 [&_th]:border [&_th]:bg-muted [&_th]:px-3 [&_th]:py-2 [&_th]:text-foreground'>
                {children}
              </table>
            </div>
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  )
}
