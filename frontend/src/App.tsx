import { useEffect, useMemo, useState } from "react";
import { APILog, Conversation, FAQ, Message, api } from "./api";

type Tab = "widget" | "admin";

export default function App() {
  const [tab, setTab] = useState<Tab>("widget");

  return (
    <main className="shell">
      <header className="topbar">
        <div>
          <h1>ChatioHub</h1>
          <p>Web Widget first, multi-channel ready AI support hub.</p>
        </div>
        <nav className="tabs">
          <button className={tab === "widget" ? "active" : ""} onClick={() => setTab("widget")}>
            Widget Demo
          </button>
          <button className={tab === "admin" ? "active" : ""} onClick={() => setTab("admin")}>
            Admin
          </button>
        </nav>
      </header>

      {tab === "widget" ? <WidgetDemo /> : <AdminPanel />}
    </main>
  );
}

function WidgetDemo() {
  // The demo keeps a stable local visitor id so refreshes continue the same browser session.
  const visitorId = useMemo(() => {
    const key = "chatio_demo_visitor_id";
    const existing = localStorage.getItem(key);
    if (existing) return existing;
    const created = `visitor_${crypto.randomUUID()}`;
    localStorage.setItem(key, created);
    return created;
  }, []);
  const [conversation, setConversation] = useState<Conversation | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [content, setContent] = useState("");
  const [error, setError] = useState("");

  async function ensureConversation() {
    if (conversation) return conversation;
    const created = await api.createConversation(visitorId);
    setConversation(created);
    return created;
  }

  async function refreshMessages(conversationId = conversation?.id) {
    if (!conversationId) return;
    const result = await api.listWidgetMessages(conversationId);
    setMessages(result.items);
  }

  async function sendMessage() {
    setError("");
    const text = content.trim();
    if (!text) return;
    try {
      const current = await ensureConversation();
      setContent("");
      await api.sendWidgetMessage(current.id, visitorId, text);
      await refreshMessages(current.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "发送失败");
    }
  }

  useEffect(() => {
    // Polling is a temporary MVP path; the real widget can replace this with WebSocket/SSE.
    const timer = window.setInterval(() => {
      void refreshMessages();
    }, 2000);
    return () => window.clearInterval(timer);
  }, [conversation?.id]);

  return (
    <section className="grid two">
      <div className="panel">
        <h2>Widget Demo</h2>
        <p className="muted">当前先用轮询展示 AI 回复，后续可替换成 WebSocket。</p>
        <div className="chat-window">
          {messages.length === 0 ? (
            <div className="empty">创建会话后发送一条消息试试。</div>
          ) : (
            messages.map((message) => (
              <div key={message.id} className={`bubble ${message.sender_type}`}>
                <span>{message.sender_type}</span>
                <p>{message.content}</p>
              </div>
            ))
          )}
        </div>
        {error && <p className="error">{error}</p>}
        <div className="composer">
          <input value={content} onChange={(event) => setContent(event.target.value)} placeholder="输入用户问题" />
          <button onClick={sendMessage}>发送</button>
        </div>
      </div>

      <div className="panel">
        <h2>How It Works</h2>
        <ol className="flow-list">
          <li>Widget 发送用户消息到 backend。</li>
          <li>Backend 保存消息并写入 Redis Stream。</li>
          <li>Worker 消费任务，检索 FAQ 并调用 AI Provider。</li>
          <li>默认 mock provider 会直接按 FAQ 回复。</li>
          <li>Admin 页面可以查看会话和 API 日志。</li>
        </ol>
      </div>
    </section>
  );
}

function AdminPanel() {
  const [token, setToken] = useState(localStorage.getItem("chatio_admin_token") || "dev-admin-token");
  const [question, setQuestion] = useState("是否支持私有部署？");
  const [answer, setAnswer] = useState("支持，可以通过 Docker Compose 一键部署。");
  const [keywords, setKeywords] = useState("私有部署,Docker,自托管");
  const [faqs, setFaqs] = useState<FAQ[]>([]);
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [logs, setLogs] = useState<APILog[]>([]);
  const [error, setError] = useState("");

  async function refreshAll() {
    setError("");
    localStorage.setItem("chatio_admin_token", token);
    try {
      const [faqResult, conversationResult, logResult] = await Promise.all([
        api.listFAQs(token),
        api.listConversations(token),
        api.listAPILogs(token),
      ]);
      setFaqs(faqResult.items);
      setConversations(conversationResult.items);
      setLogs(logResult.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载失败");
    }
  }

  async function createFAQ() {
    setError("");
    try {
      await api.createFAQ(token, {
        question,
        answer,
        keywords: keywords
          .split(",")
          .map((item) => item.trim())
          .filter(Boolean),
        enabled: true,
        priority: 0,
      });
      await refreshAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存失败");
    }
  }

  useEffect(() => {
    void refreshAll();
  }, []);

  return (
    <section className="grid admin-grid">
      <div className="panel">
        <h2>Admin Token</h2>
        <input value={token} onChange={(event) => setToken(event.target.value)} />
        <button onClick={refreshAll}>刷新数据</button>
        {error && <p className="error">{error}</p>}
      </div>

      <div className="panel">
        <h2>FAQ</h2>
        <input value={question} onChange={(event) => setQuestion(event.target.value)} placeholder="问题" />
        <textarea value={answer} onChange={(event) => setAnswer(event.target.value)} placeholder="答案" />
        <input value={keywords} onChange={(event) => setKeywords(event.target.value)} placeholder="关键词，逗号分隔" />
        <button onClick={createFAQ}>新增 FAQ</button>
        <div className="list">
          {faqs.map((faq) => (
            <article key={faq.id}>
              <strong>{faq.question}</strong>
              <p>{faq.answer}</p>
              <small>{faq.keywords.join(", ")}</small>
            </article>
          ))}
        </div>
      </div>

      <div className="panel">
        <h2>Conversations</h2>
        <div className="list">
          {conversations.map((conversation) => (
            <article key={conversation.id}>
              <strong>{conversation.title || conversation.id}</strong>
              <p>{conversation.last_message || "暂无消息"}</p>
              <small>{conversation.status}</small>
            </article>
          ))}
        </div>
      </div>

      <div className="panel">
        <h2>AI Logs</h2>
        <div className="list">
          {logs.map((log) => (
            <article key={log.id}>
              <strong>
                {log.provider} / {log.model}
              </strong>
              <p>
                {log.status} · {log.latency_ms}ms · in {log.input_tokens} / out {log.output_tokens}
              </p>
              {log.error_message && <small>{log.error_message}</small>}
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

