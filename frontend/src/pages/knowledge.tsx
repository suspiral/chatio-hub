import { useEffect, useState } from "react"
import { ChevronDown, ChevronRight, FileText, RefreshCw, Trash2 } from "lucide-react"
import { api, Document, KnowledgeChunk } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

const STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  indexed: "default",
  indexing: "secondary",
  failed: "destructive",
}

export function Knowledge() {
  const { t } = useTranslation()
  const [documents, setDocuments] = useState<Document[]>([])
  const [docTitle, setDocTitle] = useState("")
  const [docContent, setDocContent] = useState("")
  const [docLoading, setDocLoading] = useState(false)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [chunks, setChunks] = useState<KnowledgeChunk[]>([])

  useEffect(() => {
    void loadDocuments()
  }, [])

  async function loadDocuments() {
    try {
      const result = await api.listDocuments(ADMIN_TOKEN())
      setDocuments(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function createDocument() {
    if (!docTitle.trim() || !docContent.trim()) return
    setDocLoading(true)
    try {
      await api.createDocument(ADMIN_TOKEN(), {
        title: docTitle.trim(),
        content: docContent,
        source_type: "manual",
      })
      setDocTitle("")
      setDocContent("")
      await loadDocuments()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    } finally {
      setDocLoading(false)
    }
  }

  async function deleteDocument(id: string) {
    if (!confirm(t("admin.confirmDeleteDoc"))) return
    try {
      await api.deleteDocument(ADMIN_TOKEN(), id)
      if (expandedId === id) setExpandedId(null)
      await loadDocuments()
    } catch (error) {
      console.error(t("errors.deleteFailed"), error)
    }
  }

  async function reindexDocument(id: string) {
    try {
      await api.reindexDocument(ADMIN_TOKEN(), id)
      await loadDocuments()
      if (expandedId === id) await loadChunks(id)
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    }
  }

  async function loadChunks(id: string) {
    try {
      const result = await api.listChunks(ADMIN_TOKEN(), id)
      setChunks(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function toggleChunks(id: string) {
    if (expandedId === id) {
      setExpandedId(null)
      return
    }
    setExpandedId(id)
    await loadChunks(id)
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.knowledgeTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.knowledgeSubtitle")}</p>
      </div>

      {/* Create Document */}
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

      {/* Documents List */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-medium text-slate-950">{t("admin.documentList")}</h3>
          <Button variant="outline" size="sm" onClick={loadDocuments}>
            <RefreshCw className="h-4 w-4" />
          </Button>
        </div>

        {documents.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-slate-50 p-6 text-center">
            <FileText className="mx-auto h-8 w-8 text-slate-400" />
            <p className="mt-2 text-sm text-slate-600">{t("admin.noDocuments")}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {documents.map((doc) => (
              <div key={doc.id} className="rounded-lg border border-slate-200 bg-white">
                <div className="flex items-center justify-between p-4">
                  <div className="flex items-center gap-3 flex-1">
                    <button onClick={() => void toggleChunks(doc.id)} className="flex-shrink-0">
                      {expandedId === doc.id ? (
                        <ChevronDown className="h-4 w-4 text-slate-400" />
                      ) : (
                        <ChevronRight className="h-4 w-4 text-slate-400" />
                      )}
                    </button>
                    <FileText className="h-5 w-5 text-slate-400 flex-shrink-0" />
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-slate-950 truncate">{doc.title}</p>
                      <p className="text-xs text-slate-500">
                        {doc.chunk_count} chunks · {doc.status}
                        {doc.error && ` · ${doc.error}`}
                      </p>
                    </div>
                    <Badge variant={STATUS_VARIANT[doc.status] || "outline"}>{doc.status}</Badge>
                  </div>
                  <div className="flex items-center gap-2 ml-3">
                    <Button variant="outline" size="sm" onClick={() => void reindexDocument(doc.id)}>
                      <RefreshCw className="h-4 w-4" />
                    </Button>
                    <Button variant="destructive" size="sm" onClick={() => void deleteDocument(doc.id)}>
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </div>

                {expandedId === doc.id && (
                  <div className="border-t border-slate-100 bg-slate-50 p-4">
                    <div className="text-xs font-medium text-slate-700 mb-2">
                      {chunks.length} {t("admin.chunks")}
                    </div>
                    {chunks.length === 0 ? (
                      <p className="text-xs text-slate-500">{t("admin.noChunks")}</p>
                    ) : (
                      <div className="space-y-2 max-h-96 overflow-y-auto">
                        {chunks.map((chunk, idx) => (
                          <div key={chunk.id} className="rounded border border-slate-200 bg-white p-3">
                            <div className="mb-1 text-xs font-medium text-slate-600">
                              Chunk {idx + 1} · {chunk.token_count} tokens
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
