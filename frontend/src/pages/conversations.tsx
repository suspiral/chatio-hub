import { useEffect, useState } from "react"
import { MessageSquare, Search } from "lucide-react"
import { api, Conversation } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Conversations() {
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [keyword, setKeyword] = useState("")
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadConversations()
  }, [keyword])

  async function loadConversations() {
    setLoading(true)
    try {
      const result = await api.listConversations(ADMIN_TOKEN())
      let filtered = result.items
      if (keyword.trim()) {
        const kw = keyword.toLowerCase()
        filtered = filtered.filter(c =>
          c.title?.toLowerCase().includes(kw) ||
          c.visitor_id?.toLowerCase().includes(kw) ||
          c.id.toLowerCase().includes(kw)
        )
      }
      setConversations(filtered)
    } catch (error) {
      console.error("Failed to load conversations", error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">Conversations</h2>
        <p className="mt-1 text-sm text-slate-600">Manage visitor conversations</p>
      </div>

      <div className="flex gap-3">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            placeholder="Search conversations..."
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && loadConversations()}
            className="pl-9"
          />
        </div>
      </div>

      {loading ? (
        <p className="text-center text-sm text-slate-500">Loading...</p>
      ) : conversations.length === 0 ? (
        <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 p-8 text-center">
          <MessageSquare className="mx-auto h-12 w-12 text-slate-300" />
          <p className="mt-3 text-sm text-slate-600">No conversations yet</p>
        </div>
      ) : (
        <div className="space-y-3">
          {conversations.map((conv) => (
            <div key={conv.id} className="rounded-lg border border-slate-200 bg-white p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0 flex-1">
                  <p className="font-medium text-slate-950">{conv.title || conv.visitor_id}</p>
                  {conv.last_message && (
                    <p className="mt-1 truncate text-sm text-slate-600">{conv.last_message}</p>
                  )}
                </div>
                <Badge variant={conv.status === "open" ? "default" : "secondary"}>{conv.status}</Badge>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
