import { useEffect, useState } from "react"
import { BookOpen, Save } from "lucide-react"
import { api, FAQ } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Knowledge() {
  const { t } = useTranslation()
  const [faqs, setFaqs] = useState<FAQ[]>([])
  const [newQuestion, setNewQuestion] = useState("")
  const [newAnswer, setNewAnswer] = useState("")
  const [newKeywords, setNewKeywords] = useState("")
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadFAQs()
  }, [])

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

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.faqTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.faqSubtitle")}</p>
      </div>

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
                <p className="mt-1 text-sm text-slate-600">添加常见问题以辅助 AI 回答</p>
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
    </div>
  )
}
