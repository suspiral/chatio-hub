import DOMPurify from "dompurify"
import { marked } from "marked"

const ALLOWED_TAGS = [
  "p", "br", "strong", "em", "del", "code", "pre",
  "ul", "ol", "li", "blockquote", "a", "hr",
  "h1", "h2", "h3", "h4",
  "table", "thead", "tbody", "tr", "th", "td",
]

const ALLOWED_ATTR = ["href", "title"]

// renderMarkdown 将模型回复转换为清洗后的 DOM，不返回未验证的 HTML 字符串。
export function renderMarkdown(content) {
  try {
    const html = marked.parse(String(content || ""), {
      async: false,
      breaks: true,
      gfm: true,
    })
    const fragment = DOMPurify.sanitize(html, {
      ALLOWED_ATTR,
      ALLOWED_TAGS,
      ALLOW_DATA_ATTR: false,
      RETURN_DOM_FRAGMENT: true,
    })

    fragment.querySelectorAll("a").forEach(function (link) {
      var href = String(link.getAttribute("href") || "").trim()
      if (!/^(https?:\/\/|mailto:)/i.test(href)) {
        link.replaceWith(document.createTextNode(link.textContent || ""))
        return
      }
      if (/^https?:\/\//i.test(href)) {
        link.setAttribute("target", "_blank")
        link.setAttribute("rel", "noopener noreferrer")
      }
    })
    fragment.querySelectorAll("table").forEach(function (table) {
      var wrapper = document.createElement("div")
      wrapper.className = "markdown-table-wrap"
      table.replaceWith(wrapper)
      wrapper.appendChild(table)
    })

    return fragment
  } catch (error) {
    console.error("[ChatioHub] Markdown 渲染失败", error)
    var fallback = document.createDocumentFragment()
    fallback.appendChild(document.createTextNode(String(content || "")))
    return fallback
  }
}
