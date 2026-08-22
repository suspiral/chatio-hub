import { Brain, Database, MessageSquare, Network, Search, Zap } from "lucide-react";
import { Link } from "react-router-dom";

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-white">
      {/* Header */}
      <header className="border-b border-slate-200">
        <div className="mx-auto max-w-6xl px-6 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <MessageSquare className="h-6 w-6 text-blue-600" strokeWidth={2} />
              <span className="text-lg font-semibold text-slate-900">ChatioHub</span>
            </div>
            <Link
              to="/admin"
              className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50"
            >
              Admin Console
            </Link>
          </div>
        </div>
      </header>

      {/* Hero */}
      <section className="border-b border-slate-200 bg-slate-50">
        <div className="mx-auto max-w-4xl px-6 py-16 text-center">
          <h1 className="text-4xl font-bold text-slate-900">
            AI-Powered Customer Support Platform
          </h1>
          <p className="mt-4 text-lg text-slate-600">
            Open-source customer service system with RAG-based knowledge retrieval, multi-provider AI integration, and real-time conversation management.
          </p>
          <div className="mt-8 flex justify-center gap-4">
            <Link
              to="/admin"
              className="rounded-lg bg-blue-600 px-6 py-3 font-medium text-white transition hover:bg-blue-700"
            >
              Open Admin Console
            </Link>
            <a
              href="https://github.com/suuuuuu-1/chatio-hub"
              target="_blank"
              rel="noopener noreferrer"
              className="rounded-lg border border-slate-300 bg-white px-6 py-3 font-medium text-slate-700 transition hover:bg-slate-50"
            >
              View on GitHub
            </a>
          </div>
        </div>
      </section>

      {/* Core Features */}
      <section className="border-b border-slate-200">
        <div className="mx-auto max-w-6xl px-6 py-16">
          <h2 className="text-center text-2xl font-bold text-slate-900">Core Features</h2>
          <div className="mt-12 grid gap-8 md:grid-cols-3">
            <FeatureCard
              icon={<Brain className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Multi-Provider AI"
              description="Runtime-selectable OpenAI-compatible, Anthropic, DeepSeek, Gemini, mock, and custom provider configurations."
            />
            <FeatureCard
              icon={<Search className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Hybrid RAG Retrieval"
              description="Combines vector search (pgvector) and keyword search (n-gram + ILIKE), fused with Reciprocal Rank Fusion for improved recall."
            />
            <FeatureCard
              icon={<Database className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Long-Term Memory"
              description="Agent extracts facts and preferences from conversations, stores them as embeddings, and recalls relevant context."
            />
            <FeatureCard
              icon={<MessageSquare className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Real-Time Messaging"
              description="WebSocket-based message push with fallback polling. Admin and visitor clients receive instant updates."
            />
            <FeatureCard
              icon={<Zap className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Execution Tracing"
              description="Detailed reasoning traces for admin review, sanitized processing steps for public widget display."
            />
            <FeatureCard
              icon={<Network className="h-8 w-8 text-blue-600" strokeWidth={1.5} />}
              title="Tool Calling & Handoff"
              description="Agent can search knowledge, create tickets, and request human handoff with structured tool protocol."
            />
          </div>
        </div>
      </section>

      {/* Tech Stack */}
      <section className="border-b border-slate-200 bg-slate-50">
        <div className="mx-auto max-w-4xl px-6 py-16">
          <h2 className="text-center text-2xl font-bold text-slate-900">Technology Stack</h2>
          <div className="mt-12 grid gap-8 md:grid-cols-2">
            <TechStack
              title="Backend"
              items={[
                "Go (Gin framework)",
                "PostgreSQL + pgvector (storage & vectors)",
                "Redis (job queue, WebSocket pub/sub, caching)",
                "DashScope/OpenAI/Jina (embeddings)",
                "Nginx (TLS termination & reverse proxy)"
              ]}
            />
            <TechStack
              title="Frontend"
              items={[
                "React + TypeScript",
                "TailwindCSS (styling)",
                "Vite (build tool)",
                "Vanilla JS widget (embeddable, framework-free)"
              ]}
            />
          </div>
        </div>
      </section>

      {/* Quick Links */}
      <section className="py-16">
        <div className="mx-auto max-w-4xl px-6">
          <h2 className="text-center text-2xl font-bold text-slate-900">Quick Links</h2>
          <div className="mt-8 grid gap-6 md:grid-cols-3">
            <QuickLink
              to="/admin?tab=conversations"
              title="Conversations"
              description="Manage visitor conversations and view AI execution traces"
            />
            <QuickLink
              to="/admin?tab=knowledge"
              title="Knowledge Base"
              description="Upload documents and manage RAG retrieval settings"
            />
            <QuickLink
              to="/admin?tab=widget"
              title="Widget Config"
              description="Configure appearance and behavior of embeddable widget"
            />
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-slate-200 bg-slate-50">
        <div className="mx-auto max-w-6xl px-6 py-8 text-center text-sm text-slate-600">
          <p>Built as an open-source technical demonstration</p>
          <p className="mt-2">
            <a
              href="https://github.com/suuuuuu-1/chatio-hub"
              target="_blank"
              rel="noopener noreferrer"
              className="text-blue-600 hover:underline"
            >
              Documentation
            </a>
            {" · "}
            <a href="/admin" className="text-blue-600 hover:underline">
              Admin Console
            </a>
          </p>
        </div>
      </footer>
    </div>
  );
}

interface FeatureCardProps {
  icon: React.ReactNode;
  title: string;
  description: string;
}

function FeatureCard({ icon, title, description }: FeatureCardProps) {
  return (
    <div className="rounded-lg border border-slate-200 bg-white p-6">
      <div className="mb-4">{icon}</div>
      <h3 className="text-lg font-semibold text-slate-900">{title}</h3>
      <p className="mt-2 text-sm leading-relaxed text-slate-600">{description}</p>
    </div>
  );
}

interface TechStackProps {
  title: string;
  items: string[];
}

function TechStack({ title, items }: TechStackProps) {
  return (
    <div>
      <h3 className="text-lg font-semibold text-slate-900">{title}</h3>
      <ul className="mt-4 space-y-2">
        {items.map((item, index) => (
          <li key={index} className="flex items-start gap-2 text-sm text-slate-700">
            <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-blue-600" />
            <span>{item}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

interface QuickLinkProps {
  to: string;
  title: string;
  description: string;
}

function QuickLink({ to, title, description }: QuickLinkProps) {
  return (
    <Link
      to={to}
      className="block rounded-lg border border-slate-200 bg-white p-6 transition hover:border-blue-600 hover:shadow-sm"
    >
      <h3 className="font-semibold text-slate-900">{title}</h3>
      <p className="mt-2 text-sm text-slate-600">{description}</p>
    </Link>
  );
}
