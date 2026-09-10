import { Fragment, useRef, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ChevronDown, ChevronLeft, ChevronRight, FileText, Plus, RefreshCw, Search, Trash2 } from "lucide-react"
import { api, type Document } from "@/api"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Dialog, DialogContent, DialogTitle, DialogDescription } from "@/components/ui/dialog"

const STATUS_LABELS: Record<string, string> = { indexed: "已索引", indexing: "索引中", failed: "索引失败", pending: "等待索引" }
const errorMessage = (error: unknown) => error instanceof Error ? error.message : "操作失败，请重试。"

export function Knowledge({ token }: { token: string }) {
  const addButtonRef = useRef<HTMLButtonElement>(null)
  const deleteButtonRef = useRef<HTMLButtonElement | null>(null)
  const [docTitle, setDocTitle] = useState("")
  const [docContent, setDocContent] = useState("")
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Document | null>(null)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [keyword, setKeyword] = useState("")
  const [status, setStatus] = useState("")
  const [page, setPage] = useState(1)
  const queryClient = useQueryClient()
  const documentsQuery = useQuery({
    queryKey: ["admin", "documents"],
    queryFn: () => api.listDocuments(token),
    enabled: Boolean(token),
    refetchInterval: (query) => query.state.data?.items.some((doc) => doc.status === "indexing" || doc.status === "pending") ? 5000 : false,
  })
  const documents = documentsQuery.data?.items ?? []
  const filtered = documents.filter((doc) => (!status || doc.status === status) && doc.title.toLowerCase().includes(keyword.trim().toLowerCase()))
  const pageCount = Math.max(1, Math.ceil(filtered.length / 10))
  const currentPage = Math.min(page, pageCount)
  const visibleDocuments = filtered.slice((currentPage - 1) * 10, currentPage * 10)
  const chunksQuery = useQuery({
    queryKey: ["admin", "chunks", expandedId],
    queryFn: () => api.listChunks(token, expandedId!),
    enabled: Boolean(token && expandedId),
  })
  const createMutation = useMutation({
    mutationFn: (payload: { title: string; content: string }) => api.createDocument(token, { ...payload, source_type: "manual" }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "documents"] })
      setCreateOpen(false)
      setDocTitle("")
      setDocContent("")
    },
  })
  const deleteMutation = useMutation({
    mutationFn: (id: string) => api.deleteDocument(token, id),
    onSuccess: (_result, id) => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "documents"] })
      queryClient.removeQueries({ queryKey: ["admin", "chunks", id] })
      if (expandedId === id) setExpandedId(null)
      setDeleteTarget(null)
    },
  })
  const reindexMutation = useMutation({
    mutationFn: (id: string) => api.reindexDocument(token, id),
    onSuccess: (_result, id) => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "documents"] })
      void queryClient.invalidateQueries({ queryKey: ["admin", "chunks", id] })
    },
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">知识库</h1>
          <p className="mt-1 text-sm text-muted-foreground">管理知识文档，查看索引状态与检索切片。</p>
        </div>
        <Button ref={addButtonRef} onClick={() => { createMutation.reset(); setCreateOpen(true) }}><Plus className="size-4" />添加文档</Button>
      </div>
      {documentsQuery.isError && <p role="alert" className="text-sm text-destructive">{errorMessage(documentsQuery.error)} 请尝试刷新列表。</p>}
      {reindexMutation.isError && <p role="alert" className="text-sm text-destructive">{errorMessage(reindexMutation.error)}</p>}
      <section aria-label="文档列表" className="min-w-0 space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative w-full sm:w-64">
            <Search className="pointer-events-none absolute left-3 top-2.5 size-4 text-muted-foreground" />
            <Input aria-label="搜索文档" placeholder="搜索文档标题..." value={keyword} onChange={(event) => { setKeyword(event.target.value); setPage(1) }} className="pl-9" />
          </div>
          <select aria-label="索引状态" value={status} onChange={(event) => { setStatus(event.target.value); setPage(1) }} className="h-9 rounded-md border bg-background px-3 text-sm">
            <option value="">全部状态</option>
            {Object.entries(STATUS_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
          <Button variant="outline" size="icon" className="ml-auto size-9" aria-label="刷新文档列表" disabled={documentsQuery.isFetching} onClick={() => void documentsQuery.refetch()}>
            <RefreshCw className={documentsQuery.isFetching ? "size-4 animate-spin" : "size-4"} />
          </Button>
        </div>
        <div className="overflow-x-auto rounded-md border">
          <table className="w-full min-w-[620px] text-left text-sm">
            <thead className="border-b text-muted-foreground">
              <tr><th className="h-10 px-4 font-medium">文档标题</th><th className="h-10 px-4 font-medium">状态</th><th className="h-10 px-4 font-medium">切片数</th><th className="h-10 px-4 font-medium">更新时间</th><th className="h-10 px-4 text-right font-medium">操作</th></tr>
            </thead>
            <tbody>
              {documentsQuery.isLoading ? <tr><td colSpan={5} className="h-32 text-center text-muted-foreground">正在加载文档...</td></tr> : visibleDocuments.length === 0 ? (
                <tr><td colSpan={5} className="h-40 text-center"><FileText className="mx-auto mb-3 size-6 text-muted-foreground" /><p className="font-medium">{keyword || status ? "没有符合条件的文档" : "暂无文档"}</p><p className="mt-1 text-muted-foreground">{keyword || status ? "请调整搜索词或筛选条件。" : "点击「添加文档」，创建第一篇知识资料。"}</p></td></tr>
              ) : visibleDocuments.map((doc) => (
                <Fragment key={doc.id}>
                  <tr className="border-b last:border-0 hover:bg-muted/50">
                    <td className="max-w-80 px-4 py-3">
                      <button type="button" className="flex w-full items-center gap-2 text-left font-medium" aria-expanded={expandedId === doc.id} aria-label={"查看《" + doc.title + "》的切片"} onClick={() => setExpandedId(expandedId === doc.id ? null : doc.id)}>
                        {expandedId === doc.id ? <ChevronDown className="size-4 shrink-0 text-muted-foreground" /> : <ChevronRight className="size-4 shrink-0 text-muted-foreground" />}
                        <span className="truncate" title={doc.title}>{doc.title}</span>
                      </button>
                      <p className="mt-1 truncate pl-6 text-xs text-muted-foreground">{doc.source_type === "manual" ? "手动添加" : doc.source_url || "文档导入"}</p>
                    </td>
                    <td className="whitespace-nowrap px-4 py-3"><span className={"inline-flex items-center gap-2 rounded-md border px-2 py-0.5 text-xs " + (doc.status === "failed" ? "text-destructive" : "")}><span className={"size-1.5 rounded-full " + (doc.status === "indexed" ? "bg-emerald-600 dark:bg-emerald-400" : doc.status === "failed" ? "bg-destructive" : "bg-muted-foreground")} />{STATUS_LABELS[doc.status] || "未知状态"}</span></td>
                    <td className="px-4 py-3 tabular-nums">{doc.chunk_count}</td>
                    <td className="whitespace-nowrap px-4 py-3 text-muted-foreground">{new Date(doc.updated_at).toLocaleDateString("zh-CN")}</td>
                    <td className="px-4 py-3"><div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon" className="size-8" aria-label={"重新索引《" + doc.title + "》"} disabled={reindexMutation.isPending || doc.status === "indexing"} onClick={() => reindexMutation.mutate(doc.id)}><RefreshCw className="size-4" /></Button>
                      <Button variant="ghost" size="icon" className="size-8 text-muted-foreground hover:text-destructive" aria-label={"删除《" + doc.title + "》"} onClick={event => { deleteButtonRef.current = event.currentTarget; deleteMutation.reset(); setDeleteTarget(doc) }}><Trash2 className="size-4" /></Button>
                    </div></td>
                  </tr>
                  {expandedId === doc.id && <tr className="border-b bg-muted/30"><td colSpan={5} className="p-4">
                    {doc.error && <p role="alert" className="mb-3 text-destructive">{doc.error}</p>}
                    {chunksQuery.isLoading ? <p className="text-muted-foreground">正在加载切片...</p> : chunksQuery.isError ? <div role="alert">{errorMessage(chunksQuery.error)} <Button variant="outline" size="sm" onClick={() => void chunksQuery.refetch()}>重试</Button></div> : (
                      <div className="max-h-80 space-y-4 overflow-y-auto">
                        {!chunksQuery.data?.items.length && <p className="text-muted-foreground">暂无切片，索引完成后可在此查看。</p>}
                        {chunksQuery.data?.items.map((chunk) => <div key={chunk.id} className="space-y-1"><p className="text-xs font-medium text-muted-foreground">切片 {chunk.chunk_index + 1} · {chunk.token_count} 词元</p><p className="max-w-4xl whitespace-pre-wrap break-words text-sm leading-6">{chunk.content}</p></div>)}
                      </div>
                    )}
                  </td></tr>}
                </Fragment>
              ))}
            </tbody>
          </table>
        </div>
        <div className="flex items-center justify-between gap-3 text-sm">
          <p className="text-muted-foreground">共 {filtered.length} 篇文档</p>
          <div className="flex items-center gap-3">
            <span className="text-muted-foreground">{currentPage} / {pageCount} 页</span>
            <Button variant="outline" size="icon" className="size-8" aria-label="上一页文档" disabled={currentPage === 1} onClick={() => setPage(currentPage - 1)}><ChevronLeft className="size-4" /></Button>
            <Button variant="outline" size="icon" className="size-8" aria-label="下一页文档" disabled={currentPage === pageCount} onClick={() => setPage(currentPage + 1)}><ChevronRight className="size-4" /></Button>
          </div>
        </div>
      </section>
      <Dialog open={createOpen} onOpenChange={(open) => { if (!createMutation.isPending) setCreateOpen(open) }}>
        <DialogContent onCloseAutoFocus={event => { event.preventDefault(); addButtonRef.current?.focus() }}>
          <div className="space-y-2"><DialogTitle>添加文档</DialogTitle><DialogDescription>粘贴 Markdown 内容，保存后系统会自动切片并建立索引。</DialogDescription></div>
          <form className="space-y-4" onSubmit={(event) => { event.preventDefault(); if (docTitle.trim() && docContent.trim() && !createMutation.isPending) createMutation.mutate({ title: docTitle.trim(), content: docContent }) }}>
            <div className="space-y-2"><label htmlFor="document-title" className="text-sm font-medium">文档标题</label><Input id="document-title" required value={docTitle} onChange={(event) => setDocTitle(event.target.value)} placeholder="例如：Function Calling 接入指南" /></div>
            <div className="space-y-2"><label htmlFor="document-content" className="text-sm font-medium">文档内容</label><textarea id="document-content" required className="min-h-48 w-full resize-y rounded-md border bg-background px-3 py-2 text-sm placeholder:text-muted-foreground" value={docContent} onChange={(event) => setDocContent(event.target.value)} placeholder="在这里粘贴 Markdown 正文..." /></div>
            {createMutation.isError && <p role="alert" className="text-sm text-destructive">{errorMessage(createMutation.error)}</p>}
            <div className="flex justify-end gap-2"><Button type="button" variant="outline" disabled={createMutation.isPending} onClick={() => setCreateOpen(false)}>取消</Button><Button type="submit" disabled={createMutation.isPending || !docTitle.trim() || !docContent.trim()}>{createMutation.isPending ? "保存中..." : "保存文档"}</Button></div>
          </form>
        </DialogContent>
      </Dialog>
      <Dialog open={Boolean(deleteTarget)} onOpenChange={(open) => { if (!open && !deleteMutation.isPending) setDeleteTarget(null) }}>
        <DialogContent onCloseAutoFocus={event => { event.preventDefault(); (deleteButtonRef.current?.isConnected ? deleteButtonRef.current : addButtonRef.current)?.focus() }}>
          <DialogTitle>删除文档</DialogTitle>
          <DialogDescription className="break-words">确定删除「{deleteTarget?.title}」及其全部切片吗？此操作无法撤销。</DialogDescription>
          {deleteMutation.isError && <p role="alert" className="text-sm text-destructive">{errorMessage(deleteMutation.error)}</p>}
          <div className="flex justify-end gap-2"><Button autoFocus variant="outline" disabled={deleteMutation.isPending} onClick={() => setDeleteTarget(null)}>取消</Button><Button variant="destructive" disabled={deleteMutation.isPending} onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.id)}>{deleteMutation.isPending ? "删除中..." : "确认删除"}</Button></div>
        </DialogContent>
      </Dialog>
    </div>
  )
}
