import { useEffect, useState } from "react"
import { Ticket as TicketIcon, AlertCircle } from "lucide-react"
import { api, Ticket } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Tickets() {
  const [tickets, setTickets] = useState<Ticket[]>([])
  const [statusFilter, setStatusFilter] = useState("")
  const [loading, setLoading] = useState(true)
  const [selectedId, setSelectedId] = useState<string | null>(null)

  useEffect(() => {
    loadTickets()
    const interval = setInterval(loadTickets, 10000)
    return () => clearInterval(interval)
  }, [statusFilter])

  async function loadTickets() {
    setLoading(true)
    try {
      const result = await api.listTickets(ADMIN_TOKEN(), {
        status: statusFilter || undefined
      })
      setTickets(result.items)
    } catch (error) {
      console.error("加载工单失败", error)
    } finally {
      setLoading(false)
    }
  }

  async function updateStatus(ticketId: string, status: string) {
    try {
      await api.updateTicket(ADMIN_TOKEN(), ticketId, { status })
      await loadTickets()
    } catch (error) {
      console.error("更新状态失败", error)
    }
  }

  function getCategoryLabel(category: string) {
    const labels: Record<string, string> = {
      order: "订单",
      refund: "退款",
      complaint: "投诉",
      technical: "技术",
      other: "其他"
    }
    return labels[category] || category
  }

  function getPriorityVariant(priority: string) {
    if (priority === "urgent") return "destructive"
    if (priority === "high") return "default"
    return "secondary"
  }

  function getStatusVariant(status: string) {
    if (status === "open") return "destructive"
    if (status === "in_progress") return "default"
    if (status === "resolved") return "secondary"
    return "outline"
  }

  const selectedTicket = tickets.find(t => t.id === selectedId)

  return (
    <div className="flex h-full gap-6">
      {/* Left: Ticket List */}
      <div className="w-96 space-y-4 overflow-hidden flex flex-col">
        <div>
          <h2 className="text-xl font-semibold text-slate-950">工单管理</h2>
          <p className="mt-1 text-sm text-slate-600">查看和处理客户工单</p>
        </div>

        <div className="flex gap-2 flex-wrap">
          <Button
            size="sm"
            variant={statusFilter === "" ? "default" : "outline"}
            onClick={() => setStatusFilter("")}
          >
            全部
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "open" ? "default" : "outline"}
            onClick={() => setStatusFilter("open")}
          >
            🆕 待处理
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "in_progress" ? "default" : "outline"}
            onClick={() => setStatusFilter("in_progress")}
          >
            处理中
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "resolved" ? "default" : "outline"}
            onClick={() => setStatusFilter("resolved")}
          >
            已解决
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "closed" ? "default" : "outline"}
            onClick={() => setStatusFilter("closed")}
          >
            已关闭
          </Button>
        </div>

        <div className="flex-1 overflow-y-auto space-y-2">
          {loading ? (
            <div className="space-y-2">
              {[1,2,3,4].map(i => (
                <div key={i} className="h-24 animate-pulse rounded-lg bg-slate-100" />
              ))}
            </div>
          ) : tickets.length === 0 ? (
            <div className="flex items-start gap-4 rounded-lg border border-slate-200 bg-slate-50 p-6">
              <div className="rounded-lg bg-white p-3 shadow-sm">
                <TicketIcon className="h-6 w-6 text-slate-400" />
              </div>
              <div>
                <p className="text-sm font-medium text-slate-900">暂无工单</p>
                <p className="mt-1 text-sm text-slate-600">工单会自动显示在这里</p>
              </div>
            </div>
          ) : (
            tickets.map((ticket) => (
              <div
                key={ticket.id}
                onClick={() => setSelectedId(ticket.id)}
                className={`cursor-pointer rounded-lg border p-3 transition-colors ${
                  selectedId === ticket.id
                    ? "border-blue-500 bg-blue-50"
                    : "border-slate-200 bg-white hover:bg-slate-50"
                }`}
              >
                <div className="flex items-start justify-between gap-2 mb-2">
                  <p className="text-sm font-medium text-slate-950">{ticket.title}</p>
                  <Badge variant={getStatusVariant(ticket.status)}>{ticket.status}</Badge>
                </div>
                <div className="flex items-center gap-2 text-xs text-slate-500">
                  <span>{ticket.ticket_number}</span>
                  <span>·</span>
                  <span>{getCategoryLabel(ticket.category)}</span>
                  {ticket.priority !== "normal" && (
                    <>
                      <span>·</span>
                      <Badge variant={getPriorityVariant(ticket.priority)} className="text-xs">
                        {ticket.priority}
                      </Badge>
                    </>
                  )}
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Right: Ticket Detail */}
      <div className="flex-1 flex flex-col bg-white border border-slate-200 rounded-lg overflow-hidden">
        {!selectedId ? (
          <div className="flex-1 flex items-center justify-center">
            <div className="text-center">
              <TicketIcon className="mx-auto h-16 w-16 text-slate-300" />
              <p className="mt-4 text-sm text-slate-600">选择一个工单查看详情</p>
            </div>
          </div>
        ) : (
          <>
            {/* Header */}
            <div className="border-b border-slate-200 p-4">
              <div className="flex items-start justify-between">
                <div>
                  <h3 className="text-lg font-semibold text-slate-950">{selectedTicket?.title}</h3>
                  <p className="text-sm text-slate-500 mt-1">
                    工单号: {selectedTicket?.ticket_number}
                  </p>
                </div>
                <div className="flex gap-2">
                  {selectedTicket?.status === "open" && (
                    <Button
                      size="sm"
                      onClick={() => updateStatus(selectedId, "in_progress")}
                    >
                      开始处理
                    </Button>
                  )}
                  {selectedTicket?.status === "in_progress" && (
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => updateStatus(selectedId, "resolved")}
                    >
                      标记已解决
                    </Button>
                  )}
                  {selectedTicket?.status === "resolved" && (
                    <Button
                      size="sm"
                      variant="secondary"
                      onClick={() => updateStatus(selectedId, "closed")}
                    >
                      关闭工单
                    </Button>
                  )}
                </div>
              </div>
            </div>

            {/* Content */}
            <div className="flex-1 overflow-y-auto p-6 space-y-4">
              <div>
                <h4 className="text-sm font-medium text-slate-700 mb-2">工单信息</h4>
                <div className="grid grid-cols-2 gap-3 text-sm">
                  <div>
                    <span className="text-slate-500">分类:</span>
                    <span className="ml-2 text-slate-950">{getCategoryLabel(selectedTicket?.category || "")}</span>
                  </div>
                  <div>
                    <span className="text-slate-500">优先级:</span>
                    <span className="ml-2 text-slate-950">{selectedTicket?.priority}</span>
                  </div>
                  <div>
                    <span className="text-slate-500">状态:</span>
                    <span className="ml-2 text-slate-950">{selectedTicket?.status}</span>
                  </div>
                  <div>
                    <span className="text-slate-500">创建者:</span>
                    <span className="ml-2 text-slate-950">{selectedTicket?.created_by}</span>
                  </div>
                  <div className="col-span-2">
                    <span className="text-slate-500">创建时间:</span>
                    <span className="ml-2 text-slate-950">
                      {selectedTicket?.created_at ? new Date(selectedTicket.created_at).toLocaleString() : "N/A"}
                    </span>
                  </div>
                </div>
              </div>

              {selectedTicket?.description && (
                <div>
                  <h4 className="text-sm font-medium text-slate-700 mb-2">详细描述</h4>
                  <div className="rounded-lg bg-slate-50 p-4 text-sm text-slate-700 whitespace-pre-wrap">
                    {selectedTicket.description}
                  </div>
                </div>
              )}

              {selectedTicket?.conversation_id && (
                <div className="rounded-lg border border-blue-200 bg-blue-50 p-4">
                  <div className="flex items-start gap-3">
                    <AlertCircle className="h-5 w-5 text-blue-600 flex-shrink-0 mt-0.5" />
                    <div>
                      <p className="text-sm font-medium text-blue-900">关联对话</p>
                      <p className="text-sm text-blue-700 mt-1">
                        此工单关联对话 ID: {selectedTicket.conversation_id.slice(0, 20)}...
                      </p>
                    </div>
                  </div>
                </div>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  )
}
