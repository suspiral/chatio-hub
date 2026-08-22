import { useState } from "react";
import { Search, Clock, Target, FileText, Loader2, AlertCircle } from "lucide-react";
import { api } from "@/api";

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || "";

interface SearchResult {
  document_id: string;
  document_title: string;
  chunk_index: number;
  heading_path: string;
  chunk_text: string;
  score: number;
  match_type: string;
}

interface SearchResponse {
  results: SearchResult[];
  duration_ms: number;
  query: string;
  top_k: number;
}

export default function RAGPlayground() {
  const [query, setQuery] = useState("");
  const [topK, setTopK] = useState(5);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [response, setResponse] = useState<SearchResponse | null>(null);

  async function handleSearch() {
    if (!query.trim()) {
      setError("请输入检索问题");
      return;
    }

    setLoading(true);
    setError("");
    setResponse(null);

    try {
      const result = await api.searchKnowledge(ADMIN_TOKEN(), query.trim(), topK);
      setResponse(result);
    } catch (err: any) {
      setError(err.message || "检索失败");
    } finally {
      setLoading(false);
    }
  }

  function getMatchTypeBadge(matchType: string) {
    switch (matchType) {
      case "vector":
        return <span className="rounded border border-blue-200 bg-blue-50 px-2 py-0.5 text-xs font-medium text-blue-700">向量</span>;
      case "keyword":
        return <span className="rounded border border-green-200 bg-green-50 px-2 py-0.5 text-xs font-medium text-green-700">关键词</span>;
      case "hybrid":
        return <span className="rounded border border-slate-300 bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700">混合</span>;
      default:
        return null;
    }
  }

  return (
    <div className="min-h-screen bg-slate-50">
      {/* Header */}
      <div className="border-b border-slate-200 bg-white">
        <div className="mx-auto max-w-6xl px-6 py-4">
          <div className="flex items-center gap-2">
            <Search className="h-6 w-6 text-blue-600" strokeWidth={2} />
            <h1 className="text-xl font-bold text-slate-900">RAG Playground</h1>
          </div>
          <p className="mt-1 text-sm text-slate-600">
            测试混合检索（向量 + 关键词）并查看实际召回结果
          </p>
        </div>
      </div>

      {/* Main Content */}
      <div className="mx-auto max-w-6xl px-6 py-8">
        {/* Search Form */}
        <div className="rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-2">
                检索问题
              </label>
              <textarea
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && e.ctrlKey && !loading) {
                    handleSearch();
                  }
                }}
                placeholder="输入问题，例如：如何部署 ChatioHub？"
                className="w-full rounded-lg border border-slate-300 px-4 py-3 text-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                rows={3}
                disabled={loading}
              />
              <p className="mt-1 text-xs text-slate-500">按 Ctrl + Enter 快速检索</p>
            </div>

            <div>
              <label className="block text-sm font-medium text-slate-700 mb-2">
                Top K（召回数量）
              </label>
              <input
                type="number"
                value={topK}
                onChange={(e) => setTopK(Number(e.target.value))}
                min={1}
                max={20}
                className="w-32 rounded-lg border border-slate-300 px-4 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                disabled={loading}
              />
            </div>

            <button
              onClick={handleSearch}
              disabled={loading || !query.trim()}
              className="flex items-center gap-2 rounded-lg bg-blue-600 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {loading ? (
                <>
                  <Loader2 className="h-4 w-4 animate-spin" />
                  <span>检索中...</span>
                </>
              ) : (
                <>
                  <Search className="h-4 w-4" />
                  <span>检索</span>
                </>
              )}
            </button>
          </div>
        </div>

        {/* Error */}
        {error && (
          <div className="mt-6 rounded-lg border border-red-200 bg-red-50 p-4">
            <div className="flex items-start gap-2">
              <AlertCircle className="h-5 w-5 text-red-600 shrink-0 mt-0.5" />
              <div className="text-sm text-red-800">{error}</div>
            </div>
          </div>
        )}

        {/* Results */}
        {response && (
          <div className="mt-6 space-y-6">
            {/* Stats */}
            <div className="flex items-center gap-4 text-sm text-slate-600">
              <div className="flex items-center gap-1.5">
                <Target className="h-4 w-4" />
                <span>找到 {response.results.length} 个结果</span>
              </div>
              <div className="flex items-center gap-1.5">
                <Clock className="h-4 w-4" />
                <span>{response.duration_ms}ms</span>
              </div>
            </div>

            {/* Results List */}
            {response.results.length === 0 ? (
              <div className="rounded-lg border border-slate-200 bg-white p-8 text-center">
                <p className="text-sm text-slate-500">未找到相关内容</p>
              </div>
            ) : (
              <div className="space-y-4">
                {response.results.map((result, index) => (
                  <div
                    key={`${result.document_id}-${result.chunk_index}-${index}`}
                    className="rounded-lg border border-slate-200 bg-white p-6 shadow-sm transition hover:border-slate-300"
                  >
                    {/* Header */}
                    <div className="flex items-start justify-between gap-4 mb-4">
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 mb-1">
                          <FileText className="h-4 w-4 text-slate-400 shrink-0" />
                          <h3 className="font-medium text-slate-900 truncate">
                            {result.document_title}
                          </h3>
                        </div>
                        {result.heading_path && (
                          <p className="text-xs text-slate-500 truncate">
                            {result.heading_path}
                          </p>
                        )}
                      </div>
                      <div className="flex items-center gap-2 shrink-0">
                        {getMatchTypeBadge(result.match_type)}
                        <span className="rounded border border-slate-200 bg-slate-50 px-2 py-0.5 text-xs font-mono font-medium text-slate-700">
                          {result.score.toFixed(4)}
                        </span>
                      </div>
                    </div>

                    {/* Chunk Text */}
                    <div className="rounded border border-slate-200 bg-slate-50 p-4">
                      <p className="text-sm leading-relaxed text-slate-700 whitespace-pre-wrap">
                        {result.chunk_text}
                      </p>
                    </div>

                    {/* Metadata */}
                    <div className="mt-3 flex items-center gap-4 text-xs text-slate-500">
                      <span>Chunk #{result.chunk_index + 1}</span>
                      <span>Document ID: {result.document_id}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
