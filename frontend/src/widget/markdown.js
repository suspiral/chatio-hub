import DOMPurify from "dompurify"
import { marked } from "marked"
import {
  repairIncompleteMarkdown,
  splitMarkdownBlocks,
} from "../lib/streaming-markdown"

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

// renderStreamingBlocks 以块级增量方式把流式 Markdown 渲染到容器内：
// 已闭合的旧块 DOM 直接复用不动，只重新解析并替换最后一个正在增长的块，
// 既避免 O(n^2) 重算，也防止流式期间打断用户划选复制文本。
export function renderStreamingBlocks(container, content, fallbackText) {
  var text = String(content || "")
  if (!text.trim()) {
    container.textContent = fallbackText || "正在生成…"
    return
  }

  var repaired = repairIncompleteMarkdown(text)
  var blocks = splitMarkdownBlocks(repaired)
  if (!blocks.length) {
    container.textContent = text
    return
  }

  // 如果之前只放了纯文本占位，先清空再切到块级结构
  if (!container.querySelector(".md-block")) {
    container.textContent = ""
  }

  var existing = container.querySelectorAll(":scope > .md-block")
  for (var i = 0; i < blocks.length; i++) {
    var blockRaw = blocks[i]
    var node = existing[i]
    if (node && node.dataset.raw === blockRaw) {
      continue
    }
    if (!node) {
      node = document.createElement("div")
      node.className = "md-block"
      container.appendChild(node)
    }
    node.dataset.raw = blockRaw
    node.textContent = ""
    node.appendChild(renderMarkdown(blockRaw))
  }

  // 若发生 reset 或块合并导致块数量减少，移除多余尾节点
  for (var j = existing.length - 1; j >= blocks.length; j--) {
    existing[j].remove()
  }
}
