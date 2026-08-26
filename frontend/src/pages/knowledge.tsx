import { useEffect, useState } from "react"
import { ChevronDown, ChevronRight, FileText, RefreshCw, Trash2 } from "lucide-react"
import { api, Document, KnowledgeChunk } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  indexed: "default",
  indexing: "secondary",
  failed: "destructive",
}

const STATUS_LABELS: Record<string, string> = {
  indexed: "已索引",
  indexing: "索引中",
  failed: "索引失败",
  pending: "等待索引",
}

export function Knowledge({ token }: { token: string }) {
  const { t } = useTranslation()
  const [documents, setDocuments] = useState<Document[]>([])
  const [docTitle, setDocTitle] = useState("")
  const [docContent, setDocContent] = useState("")
  const [docLoading, setDocLoading] = useState(false)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [chunks, setChunks] = useState<KnowledgeChunk[]>([])
  const [loadingDocuments, setLoadingDocuments] = useState(true)
  const [loadingChunks, setLoadingChunks] = useState(false)
  const [error, setError] = useState("")

  useEffect(() => {
    void loadDocuments()
  }, [])

  async function loadDocuments() {
    setError("")
    try {
      const result = await api.listDocuments(token)
      setDocuments(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.loadFailed"))
    } finally {
      setLoadingDocuments(false)
    }
  }

  async function createDocument() {
    if (!docTitle.trim() || !docContent.trim()) return
    setDocLoading(true)
    setError("")
    try {
      await api.createDocument(token, {
        title: docTitle.trim(),
        content: docContent,
        source_type: "manual",
      })
      setDocTitle("")
      setDocContent("")
      await loadDocuments()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.saveFailed"))
    } finally {
      setDocLoading(false)
    }
  }

  async function deleteDocument(id: string) {
    if (!confirm(t("admin.confirmDeleteDoc"))) return
    try {
      await api.deleteDocument(token, id)
      if (expandedId === id) setExpandedId(null)
      await loadDocuments()
    } catch (error) {
      console.error(t("errors.deleteFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.deleteFailed"))
    }
  }

  async function reindexDocument(id: string) {
    try {
      await api.reindexDocument(token, id)
      await loadDocuments()
      if (expandedId === id) await loadChunks(id)
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.saveFailed"))
    }
  }

  async function loadChunks(id: string) {
    setLoadingChunks(true)
    setError("")
    try {
      const result = await api.listChunks(token, id)
      setChunks(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.loadFailed"))
    } finally {
      setLoadingChunks(false)
    }
  }

  async function toggleChunks(id: string) {
    if (expandedId === id) {
      setExpandedId(null)
      return
    }
    setExpandedId(id)
    setChunks([])
    await loadChunks(id)
  }

  return (
    <div className="space-y-6">
      {error && (
        <p className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700" role="alert">
          {error}
        </p>
      )}

      {/* 添加文档 */}
      <div className="rounded-lg border border-slate-200 bg-white p-5">
        <h3 className="mb-4 text-sm font-medium text-slate-950">{t("admin.addDocument")}</h3>
        <div className="space-y-3">
          <Input
            placeholder={t("admin.docTitlePlaceholder")}
            value={docTitle}
            onChange={(e) => setDocTitle(e.target.value)}
          />
          <textarea
            className="min-h-[120px] w-full rounded-md border border-slate-200 px-3 py-2 text-sm focus:border-slate-950 focus:outline-none focus:ring-1 focus:ring-slate-950"
            placeholder={t("admin.docContentPlaceholder")}
            value={docContent}
            onChange={(e) => setDocContent(e.target.value)}
          />
          <Button onClick={createDocument} disabled={docLoading || !docTitle.trim() || !docContent.trim()}>
            {docLoading ? t("common.saving") : t("common.save")}
          </Button>
        </div>
      </div>

      {/* 文档列表 */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-medium text-slate-950">{t("admin.documentList")}</h3>
          <Button variant="outline" size="sm" onClick={loadDocuments} aria-label="刷新文档列表">
            <RefreshCw className="h-4 w-4" />
          </Button>
        </div>

        {loadingDocuments ? (
          <div className="space-y-2">
            {[1, 2, 3].map((item) => (
              <div key={item} className="h-20 animate-pulse rounded-lg bg-slate-100" />
            ))}
          </div>
        ) : documents.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-slate-50 p-6 text-center">
            <FileText className="mx-auto h-8 w-8 text-slate-400" />
            <p className="mt-2 text-sm text-slate-600">{t("admin.noDocuments")}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {documents.map((doc) => (
              <div key={doc.id} className="rounded-lg border border-slate-200 bg-white">
                <div className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
                  <div className="flex w-full min-w-0 flex-1 items-center gap-3">
                    <button
                      onClick={() => void toggleChunks(doc.id)}
                      className="flex-shrink-0"
                      aria-label={expandedId === doc.id ? `收起《${doc.title}》的切片` : `展开《${doc.title}》的切片`}
                    >
                      {expandedId === doc.id ? (
                        <ChevronDown className="h-4 w-4 text-slate-400" />
                      ) : (
                        <ChevronRight className="h-4 w-4 text-slate-400" />
                      )}
                    </button>
                    <FileText className="h-5 w-5 text-slate-400 flex-shrink-0" />
                    <div className="flex-1 min-w-0">
                      <p className="truncate text-sm font-medium text-slate-950">{doc.title}</p>
                      <p className="text-xs text-slate-500">
                        {doc.chunk_count} 个切片 · {STATUS_LABELS[doc.status] || doc.status}
                        {doc.error && ` · ${doc.error}`}
                      </p>
                    </div>
                    <Badge variant={STATUS_VARIANT[doc.status] || "outline"}>{STATUS_LABELS[doc.status] || "未知状态"}</Badge>
                  </div>
                  <div className="flex w-full items-center justify-end gap-2 sm:ml-3 sm:w-auto">
                    <Button variant="outline" size="sm" onClick={() => void reindexDocument(doc.id)} aria-label={`重新索引《${doc.title}》`}>
                      <RefreshCw className="h-4 w-4" />
                    </Button>
                    <Button variant="destructive" size="sm" onClick={() => void deleteDocument(doc.id)} aria-label={`删除《${doc.title}》`}>
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </div>

                {expandedId === doc.id && (
                  <div className="border-t border-slate-100 bg-slate-50 p-4">
                    <div className="text-xs font-medium text-slate-700 mb-2">
                      {chunks.length} {t("admin.chunks")}
                    </div>
                    {loadingChunks ? (
                      <p className="text-xs text-slate-500">{t("common.loading")}</p>
                    ) : chunks.length === 0 ? (
                      <p className="text-xs text-slate-500">{t("admin.noChunks")}</p>
                    ) : (
                      <div className="space-y-2 max-h-96 overflow-y-auto">
                        {chunks.map((chunk, idx) => (
                          <div key={chunk.id} className="rounded border border-slate-200 bg-white p-3">
                            <div className="mb-1 text-xs font-medium text-slate-600">
                              切片 {idx + 1} · {chunk.token_count} 词元
                            </div>
                            <p className="text-xs text-slate-700 whitespace-pre-wrap line-clamp-4">
                              {chunk.content}
                            </p>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
