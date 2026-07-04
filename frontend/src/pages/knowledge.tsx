import { useEffect, useState } from "react"
import { BookOpen, ChevronDown, ChevronRight, FileText, RefreshCw, Save, Trash2 } from "lucide-react"
import { api, Document, FAQ, KnowledgeChunk } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

type Tab = "faq" | "documents"

const STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  indexed: "default",
  indexing: "secondary",
  failed: "destructive",
}

export function Knowledge() {
  const { t } = useTranslation()
  const [tab, setTab] = useState<Tab>("faq")

  // FAQ state
  const [faqs, setFaqs] = useState<FAQ[]>([])
  const [newQuestion, setNewQuestion] = useState("")
  const [newAnswer, setNewAnswer] = useState("")
  const [newKeywords, setNewKeywords] = useState("")
  const [loading, setLoading] = useState(false)

  // Document state
  const [documents, setDocuments] = useState<Document[]>([])
  const [docTitle, setDocTitle] = useState("")
  const [docContent, setDocContent] = useState("")
  const [docLoading, setDocLoading] = useState(false)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [chunks, setChunks] = useState<KnowledgeChunk[]>([])

  useEffect(() => {
    if (tab === "faq") loadFAQs()
  }, [tab])

  async function loadFAQs() {
    try {
      const result = await api.listFAQs(ADMIN_TOKEN())
      setFaqs(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function createFAQ() {
    if (!newQuestion.trim() || !newAnswer.trim()) return
    setLoading(true)
    try {
      await api.createFAQ(ADMIN_TOKEN(), {
        question: newQuestion.trim(),
        answer: newAnswer.trim(),
        keywords: newKeywords.split(",").map((k) => k.trim()).filter(Boolean),
        enabled: true,
        priority: 0,
      })
      setNewQuestion("")
      setNewAnswer("")
      setNewKeywords("")
      await loadFAQs()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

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
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.faqTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.faqSubtitle")}</p>
      </div>

      <div className="flex gap-2 border-b border-slate-200">
        <button
          className={`px-4 py-2 text-sm font-medium ${tab === "faq" ? "border-b-2 border-slate-950 text-slate-950" : "text-slate-500"}`}
          onClick={() => setTab("faq")}
        >
          <BookOpen className="mr-2 inline h-4 w-4" />
          {t("admin.faqTab")}
        </button>
        <button
          className={`px-4 py-2 text-sm font-medium ${tab === "documents" ? "border-b-2 border-slate-950 text-slate-950" : "text-slate-500"}`}
          onClick={() => { setTab("documents"); void loadDocuments() }}
        >
          <FileText className="mr-2 inline h-4 w-4" />
          {t("admin.documentsTab")}
        </button>
      </div>

      {tab === "faq" ? (
        <div className="rounded-lg border border-slate-200 bg-white">
          <div className="border-b border-slate-200 bg-slate-50 p-4">
            <div className="grid gap-3 lg:grid-cols-2">
              <Input placeholder={t("admin.questionPlaceholder")} value={newQuestion} onChange={(e) => setNewQuestion(e.target.value)} />
              <Input placeholder={t("admin.keywordsPlaceholder")} value={newKeywords} onChange={(e) => setNewKeywords(e.target.value)} />
              <textarea
                className="min-h-24 w-full rounded-md border border-slate-200 px-3 py-2 text-sm lg:col-span-2"
                placeholder={t("admin.answerPlaceholder")}
                value={newAnswer}
                onChange={(e) => setNewAnswer(e.target.value)}
              />
            </div>
            <div className="mt-3 flex justify-end">
              <Button onClick={createFAQ} disabled={loading}>
                <Save className="h-4 w-4" />
                {t("admin.saveFaq")}
              </Button>
            </div>
          </div>

          <div className="max-h-96 overflow-auto">
            {faqs.length === 0 ? (
              <div className="flex items-start gap-4 p-6">
                <div className="rounded-lg bg-slate-50 p-3 shadow-sm">
                  <BookOpen className="h-6 w-6 text-slate-400" />
                </div>
                <div>
                  <p className="text-sm font-medium text-slate-900">{t("admin.noFaq")}</p>
                  <p className="mt-1 text-sm text-slate-600">{t("admin.faqHint")}</p>
                </div>
              </div>
            ) : (
              faqs.map((faq) => (
                <div key={faq.id} className="border-b border-slate-100 p-4 last:border-b-0">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0 flex-1">
                      <p className="font-medium text-slate-950">{faq.question}</p>
                      <p className="mt-1 text-sm text-slate-600">{faq.answer}</p>
                      {faq.keywords.length > 0 && (
                        <div className="mt-2 flex flex-wrap gap-1">
                          {faq.keywords.map((kw) => (
                            <Badge key={kw} variant="secondary">{kw}</Badge>
                          ))}
                        </div>
                      )}
                    </div>
                    <Badge variant={faq.enabled ? "default" : "secondary"}>{faq.enabled ? t("common.enabled") : t("common.off")}</Badge>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      ) : (
        <div className="rounded-lg border border-slate-200 bg-white">
          <div className="border-b border-slate-200 bg-slate-50 p-4">
            <div className="space-y-3">
              <Input placeholder={t("admin.docTitlePlaceholder")} value={docTitle} onChange={(e) => setDocTitle(e.target.value)} />
              <textarea
                className="min-h-32 w-full rounded-md border border-slate-200 px-3 py-2 text-sm"
                placeholder={t("admin.docContentPlaceholder")}
                value={docContent}
                onChange={(e) => setDocContent(e.target.value)}
              />
            </div>
            <div className="mt-3 flex justify-end">
              <Button onClick={createDocument} disabled={docLoading}>
                <Save className="h-4 w-4" />
                {t("admin.uploadDoc")}
              </Button>
            </div>
          </div>

          <div className="max-h-[28rem] overflow-auto">
            {documents.length === 0 ? (
              <div className="flex items-start gap-4 p-6">
                <div className="rounded-lg bg-slate-50 p-3 shadow-sm">
                  <FileText className="h-6 w-6 text-slate-400" />
                </div>
                <div>
                  <p className="text-sm font-medium text-slate-900">{t("admin.noDocs")}</p>
                  <p className="mt-1 text-sm text-slate-600">{t("admin.docsHint")}</p>
                </div>
              </div>
            ) : (
              documents.map((doc) => (
                <div key={doc.id} className="border-b border-slate-100 p-4 last:border-b-0">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <p className="font-medium text-slate-950">{doc.title}</p>
                        <Badge variant={STATUS_VARIANT[doc.status] ?? "outline"}>{doc.status}</Badge>
                      </div>
                      <p className="mt-1 text-xs text-slate-500">
                        {doc.chunk_count} {t("admin.chunks")} · {doc.source_type}
                      </p>
                      {doc.error && (
                        <p className="mt-1 text-xs text-red-600">{doc.error}</p>
                      )}
                    </div>
                    <div className="flex items-center gap-1">
                      <Button variant="outline" size="sm" onClick={() => toggleChunks(doc.id)}>
                        {expandedId === doc.id ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
                        {t("admin.viewChunks")}
                      </Button>
                      <Button variant="outline" size="sm" onClick={() => void reindexDocument(doc.id)}>
                        <RefreshCw className="h-4 w-4" />
                        {t("admin.reindex")}
                      </Button>
                      <Button variant="outline" size="sm" onClick={() => void deleteDocument(doc.id)}>
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  </div>

                  {expandedId === doc.id && (
                    <div className="mt-3 space-y-2 rounded-md bg-slate-50 p-3">
                      {chunks.length === 0 ? (
                        <p className="text-xs text-slate-500">{t("admin.noChunks")}</p>
                      ) : (
                        chunks.map((c) => (
                          <div key={c.id} className="rounded border border-slate-200 bg-white p-2">
                            <p className="mb-1 text-xs font-medium text-slate-500">
                              #{c.chunk_index} · {c.token_count} {t("admin.tokens")}
                            </p>
                            <p className="whitespace-pre-wrap text-sm text-slate-700">{c.content}</p>
                          </div>
                        ))
                      )}
                    </div>
                  )}
                </div>
              ))
            )}
          </div>
        </div>
      )}
    </div>
  )
}
