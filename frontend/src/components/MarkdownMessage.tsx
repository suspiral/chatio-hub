import ReactMarkdown, { type Components } from "react-markdown"
import remarkGfm from "remark-gfm"

const components: Components = {
  p: ({ node: _node, ...props }) => <p className="mb-2 last:mb-0" {...props} />,
  h1: ({ node: _node, ...props }) => <h1 className="mb-2 mt-3 text-lg font-semibold first:mt-0" {...props} />,
  h2: ({ node: _node, ...props }) => <h2 className="mb-2 mt-3 text-base font-semibold first:mt-0" {...props} />,
  h3: ({ node: _node, ...props }) => <h3 className="mb-1.5 mt-2.5 text-sm font-semibold first:mt-0" {...props} />,
  h4: ({ node: _node, ...props }) => <h4 className="mb-1.5 mt-2 text-sm font-semibold first:mt-0" {...props} />,
  ul: ({ node: _node, ...props }) => <ul className="my-2 list-disc space-y-1 pl-5" {...props} />,
  ol: ({ node: _node, ...props }) => <ol className="my-2 list-decimal space-y-1 pl-5" {...props} />,
  li: ({ node: _node, ...props }) => <li className="pl-0.5" {...props} />,
  blockquote: ({ node: _node, ...props }) => (
    <blockquote className="my-2 border-l-2 border-slate-300 bg-slate-50 px-3 py-2 text-slate-600" {...props} />
  ),
  code: ({ node: _node, ...props }) => (
    <code className="rounded bg-slate-100 px-1 py-0.5 font-mono text-[0.9em] text-red-700" {...props} />
  ),
  pre: ({ node: _node, ...props }) => (
    <pre className="my-2 max-w-full overflow-x-auto rounded-md bg-slate-950 p-3 text-xs leading-5 text-slate-100 [&_code]:bg-transparent [&_code]:p-0 [&_code]:text-inherit" {...props} />
  ),
  a: ({ node: _node, href, children, ...props }) => {
    const safeHref = href && /^(https?:\/\/|mailto:)/i.test(href) ? href : ""
    if (!safeHref) return <span>{children}</span>
    const isEmailLink = /^mailto:/i.test(safeHref)
    return (
      <a
        href={safeHref}
        className="text-blue-700 underline underline-offset-2"
        target={isEmailLink ? undefined : "_blank"}
        rel={isEmailLink ? undefined : "noopener noreferrer"}
        {...props}
      >
        {children}
      </a>
    )
  },
  hr: ({ node: _node, ...props }) => <hr className="my-3 border-slate-200" {...props} />,
  table: ({ node: _node, ...props }) => (
    <div className="my-2 max-w-full overflow-x-auto">
      <table className="w-full border-collapse text-xs" {...props} />
    </div>
  ),
  th: ({ node: _node, ...props }) => <th className="border border-slate-200 bg-slate-50 px-2 py-1.5 text-left font-semibold" {...props} />,
  td: ({ node: _node, ...props }) => <td className="border border-slate-200 px-2 py-1.5 text-left" {...props} />,
  img: () => null,
}

export function MarkdownMessage({ content }: { content: string }) {
  return (
    <div className="min-w-0 break-words text-sm">
      <ReactMarkdown remarkPlugins={[remarkGfm]} components={components} skipHtml>
        {content}
      </ReactMarkdown>
    </div>
  )
}
