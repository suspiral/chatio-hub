import { useEffect, useState } from "react"
import { BookOpen, Save } from "lucide-react"
import { api, FAQ } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

const ADMIN_TOKEN = localStorage.getItem("chatio_admin_token") || "dev-admin-token"

export function Knowledge() {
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
      const result = await api.listFAQs(ADMIN_TOKEN)
      setFaqs(result.items)
    } catch (error) {
      console.error("Failed to load FAQs", error)
    }
  }

  async function createFAQ() {
    if (!newQuestion.trim() || !newAnswer.trim()) return
    setLoading(true)
    try {
      await api.createFAQ(ADMIN_TOKEN, {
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
      console.error("Failed to create FAQ", error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">Knowledge Base</h2>
        <p className="mt-1 text-sm text-slate-600">Manage FAQs and pre-defined answers</p>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white">
        <div className="border-b border-slate-200 bg-slate-50 p-4">
          <div className="grid gap-3 lg:grid-cols-2">
            <Input placeholder="Question" value={newQuestion} onChange={(e) => setNewQuestion(e.target.value)} />
            <Input placeholder="Keywords (comma separated)" value={newKeywords} onChange={(e) => setNewKeywords(e.target.value)} />
            <textarea
              className="min-h-24 w-full rounded-md border border-slate-200 px-3 py-2 text-sm lg:col-span-2"
              placeholder="Answer"
              value={newAnswer}
              onChange={(e) => setNewAnswer(e.target.value)}
            />
          </div>
          <div className="mt-3 flex justify-end">
            <Button onClick={createFAQ} disabled={loading}>
              <Save className="h-4 w-4" />
              Save FAQ
            </Button>
          </div>
        </div>

        <div className="max-h-96 overflow-auto">
          {faqs.length === 0 ? (
            <div className="p-8 text-center">
              <BookOpen className="mx-auto h-12 w-12 text-slate-300" />
              <p className="mt-3 text-sm text-slate-600">No FAQs yet</p>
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
                  <Badge variant={faq.enabled ? "default" : "secondary"}>{faq.enabled ? "Enabled" : "Disabled"}</Badge>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  )
}
