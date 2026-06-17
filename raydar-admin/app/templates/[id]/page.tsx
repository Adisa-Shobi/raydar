"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { Nav } from "@/components/Nav";
import type { ParsingRules, Template, TemplateStats, TestResult } from "@/types";

// ─── Fetchers ─────────────────────────────────────────────────────────────────

async function fetchTemplate(id: string): Promise<Template> {
  const res = await fetch(`/api/templates/${id}`);
  if (!res.ok) throw new Error("Not found");
  return res.json();
}

async function fetchStats(id: string): Promise<TemplateStats> {
  const res = await fetch(`/api/templates/${id}/stats`);
  if (!res.ok) throw new Error("Failed to load stats");
  return res.json();
}

interface TestPayload {
  from: string;
  subject: string;
  body: string;
  received_at: string;
}

// ─── Page ─────────────────────────────────────────────────────────────────────

type Tab = "test" | "rules" | "stats";

export default function TemplateDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();
  const queryClient = useQueryClient();
  const [tab, setTab] = useState<Tab>("test");

  const {
    data: template,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["template", id],
    queryFn: () => fetchTemplate(id),
  });

  const deleteMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/templates/${id}`, { method: "DELETE" });
      if (!res.ok) {
        const body = await res.json();
        throw new Error(body?.error?.message ?? "Delete failed");
      }
    },
    onSuccess: () => router.push("/templates"),
  });

  const publishMutation = useMutation({
    mutationFn: async () => {
      const res = await fetch(`/api/templates/${id}/publish`, { method: "POST" });
      if (!res.ok) {
        const body = await res.json();
        throw new Error(body?.error?.message ?? "Publish failed");
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["template", id] });
      queryClient.invalidateQueries({ queryKey: ["templates"] });
    },
  });

  function handleDelete() {
    if (!template) return;
    if (!confirm(`Delete all versions of "${template.provider_name}"? This cannot be undone.`))
      return;
    deleteMutation.mutate();
  }

  if (isLoading)
    return (
      <Shell>
        <div className="space-y-4">
          <div className="h-8 w-48 bg-surface-high rounded-xl animate-pulse" />
          <div className="h-4 w-32 bg-surface-high rounded-lg animate-pulse" />
        </div>
      </Shell>
    );

  if (error || !template)
    return (
      <Shell>
        <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
          Template not found.{" "}
          <Link href="/templates" className="underline">
            Back to templates
          </Link>
        </div>
      </Shell>
    );

  return (
    <div className="min-h-screen bg-surface">
      <Nav />

      <main className="max-w-5xl mx-auto px-8 py-12">
        {/* Header */}
        <div className="mb-10 animate-enter stagger-1">
          <div className="flex items-start justify-between">
            <div>
              <Link
                href="/templates"
                className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
              >
                ← Templates
              </Link>
              <h1 className="text-3xl font-semibold text-primary mt-3">{template.provider_name}</h1>
              <p className="text-sm text-on-surface-variant mt-1">{template.bank_email}</p>
              <div className="flex items-center gap-2 mt-3">
                {template.regions.map((r) => (
                  <span
                    key={r}
                    className="text-xs bg-surface-high text-on-surface-variant px-2 py-0.5 rounded-md tabular"
                  >
                    {r}
                  </span>
                ))}
                <span className="text-xs text-outline tabular">v{template.version}</span>
                {template.is_published ? (
                  <span className="text-xs font-medium bg-success-container text-on-success-container px-2 py-0.5 rounded-md">
                    Published
                  </span>
                ) : (
                  <span className="text-xs font-medium bg-warning-container text-on-warning-container px-2 py-0.5 rounded-md">
                    Draft
                  </span>
                )}
              </div>
            </div>

            <div className="flex items-center gap-5 mt-1">
              {!template.is_published && (
                <button
                  type="button"
                  onClick={() => publishMutation.mutate()}
                  disabled={publishMutation.isPending}
                  className="text-xs font-medium bg-primary text-on-primary px-3 py-1.5 rounded-lg hover:bg-primary/90 disabled:opacity-50 transition-colors"
                >
                  {publishMutation.isPending ? "Publishing…" : "Publish"}
                </button>
              )}
              <Link
                href={`/templates/${id}/edit`}
                className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
              >
                Edit
              </Link>
              <button
                type="button"
                onClick={handleDelete}
                disabled={deleteMutation.isPending}
                className="text-xs text-on-surface-variant hover:text-error disabled:opacity-40 transition-colors"
              >
                {deleteMutation.isPending ? "Deleting…" : "Delete"}
              </button>
            </div>
          </div>

          {publishMutation.error && (
            <div className="mt-4 text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
              {publishMutation.error.message}
            </div>
          )}
          {deleteMutation.error && (
            <div className="mt-4 text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
              {deleteMutation.error.message}
            </div>
          )}
        </div>

        {/* Tabs */}
        <div className="flex gap-8 border-b border-outline-variant/20 mb-10 animate-enter stagger-2">
          {(["test", "rules", "stats"] as Tab[]).map((t) => (
            <button
              key={t}
              type="button"
              onClick={() => setTab(t)}
              className={`pb-4 text-sm capitalize border-b-2 -mb-px transition-colors ${
                tab === t
                  ? "border-primary text-primary font-medium"
                  : "border-transparent text-on-surface-variant hover:text-on-surface"
              }`}
            >
              {t}
            </button>
          ))}
        </div>

        <div className="animate-enter stagger-3">
          {tab === "test" && <TestPanel template={template} />}
          {tab === "rules" && <RulesPanel rules={template.rules} />}
          {tab === "stats" && <StatsPanel templateId={id} />}
        </div>
      </main>
    </div>
  );
}

// ─── Test Panel ───────────────────────────────────────────────────────────────

function TestPanel({ template }: { template: Template }) {
  const [from, setFrom] = useState(template.bank_email);
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [receivedAt, setReceivedAt] = useState(() => {
    const now = new Date();
    now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
    return now.toISOString().slice(0, 16);
  });

  const testMutation = useMutation({
    mutationFn: async (payload: TestPayload): Promise<TestResult> => {
      const res = await fetch(`/api/templates/${template.id}/test`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data?.error?.message ?? "Test failed");
      return data;
    },
  });

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    testMutation.mutate({ from, subject, body, received_at: new Date(receivedAt).toISOString() });
  }

  return (
    <div className="grid grid-cols-[2fr_3fr] gap-10 items-start">
      {/* Form */}
      <form onSubmit={handleSubmit} className="space-y-5">
        <Field label="From">
          <Input type="email" value={from} onChange={setFrom} required />
        </Field>
        <Field label="Subject">
          <Input type="text" value={subject} onChange={setSubject} />
        </Field>
        <Field label="Email body">
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            required
            rows={12}
            placeholder="Paste the email body here…"
            className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm font-mono text-on-surface placeholder:text-on-surface-variant/40 focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y leading-relaxed"
          />
        </Field>
        <Field label="Received at">
          <input
            type="datetime-local"
            value={receivedAt}
            onChange={(e) => setReceivedAt(e.target.value)}
            className="bg-surface-high rounded-xl px-4 py-3 text-sm text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
        </Field>

        {testMutation.error && (
          <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            {testMutation.error.message}
          </div>
        )}

        <button
          type="submit"
          disabled={testMutation.isPending}
          className="w-full bg-primary text-on-primary text-sm font-medium py-3 rounded-xl hover:bg-primary/90 disabled:opacity-50 transition-colors"
        >
          {testMutation.isPending ? "Parsing…" : "Run test"}
        </button>
      </form>

      {/* Result */}
      {testMutation.data ? (
        <TransactionCard result={testMutation.data} providerName={template.provider_name} />
      ) : (
        <div className="flex flex-col items-center justify-center py-24 bg-surface-low rounded-2xl gap-3">
          <div className="w-10 h-10 rounded-xl bg-surface-high flex items-center justify-center">
            <span className="text-lg">⚡</span>
          </div>
          <p className="text-sm font-medium text-on-surface-variant">
            Run a test to parse an email
          </p>
          <p className="text-xs text-outline text-center max-w-[200px]">
            Paste an email body and see the extracted transaction
          </p>
        </div>
      )}
    </div>
  );
}

// ─── Transaction Card ─────────────────────────────────────────────────────────

function TransactionCard({ result, providerName }: { result: TestResult; providerName: string }) {
  const confidence = result.confidence;
  const [confColor, confBar] =
    confidence >= 0.8
      ? ["text-confidence-high", "bg-confidence-high"]
      : confidence >= 0.5
        ? ["text-confidence-medium", "bg-confidence-medium"]
        : ["text-confidence-low", "bg-confidence-low"];

  const date = new Date(result.transaction_date).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });

  return (
    <div className="animate-result space-y-3">
      {/* The card — mimics what a user sees in the app */}
      <div className="bg-surface-lowest rounded-2xl overflow-hidden">
        {/* Provider stripe */}
        <div className="bg-primary px-6 py-3.5">
          <p className="text-xs font-medium tracking-widest uppercase text-on-primary/50">
            {providerName}
          </p>
        </div>

        {/* Amount + type */}
        <div className="px-6 pt-6 pb-5">
          <div className="flex items-start justify-between gap-4">
            <div>
              <p className="text-3xl font-semibold text-primary tracking-tight tabular">
                {result.currency} {result.amount.toFixed(2)}
              </p>
              <p className="text-base text-on-surface mt-2">{result.merchant_name}</p>
              <p className="text-sm text-on-surface-variant mt-0.5">{date}</p>
            </div>
            {result.transaction_type && (
              <span className="text-xs font-medium bg-surface-high text-on-surface-variant px-2.5 py-1 rounded-lg mt-1 shrink-0">
                {result.transaction_type}
              </span>
            )}
          </div>
        </div>

        {/* Technical fields */}
        <div className="border-t border-outline-variant/10 px-6 py-5 space-y-3">
          {result.raw_merchant_name !== result.merchant_name && (
            <MetaRow label="Raw merchant" value={result.raw_merchant_name} mono />
          )}
          {result.description && <MetaRow label="Description" value={result.description} />}

          {/* Confidence */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-xs text-on-surface-variant">Confidence</span>
              <span className={`text-xs font-semibold tabular ${confColor}`}>
                {(confidence * 100).toFixed(1)}%
              </span>
            </div>
            <div className="h-1 bg-surface-high rounded-full overflow-hidden">
              <div
                className={`h-full rounded-full transition-all duration-700 ${confBar}`}
                style={{ width: `${confidence * 100}%` }}
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

function MetaRow({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <span className="text-xs text-on-surface-variant shrink-0">{label}</span>
      <span className={`text-xs text-on-surface text-right truncate ${mono ? "font-mono" : ""}`}>
        {value}
      </span>
    </div>
  );
}

// ─── Rules Panel ──────────────────────────────────────────────────────────────

function RulesPanel({ rules }: { rules: ParsingRules }) {
  return (
    <div className="bg-surface-lowest rounded-2xl overflow-hidden max-w-2xl">
      <div className="px-6 py-4 border-b border-outline-variant/10">
        <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
          Parsing Rules
        </p>
      </div>
      <div className="divide-y divide-outline-variant/10">
        <RuleRow label="Amount pattern" value={rules.amount_pattern} mono />
        <RuleRow label="Merchant type" value={rules.merchant_extraction.type} />
        <RuleRow label="Merchant pattern" value={rules.merchant_extraction.pattern} mono />
        {rules.date_formats && rules.date_formats.length > 0 && (
          <RuleRow label="Date formats" value={rules.date_formats.join(" · ")} mono />
        )}
        {rules.currency && <RuleRow label="Currency" value={rules.currency} />}
        {rules.currency_pattern && (
          <RuleRow label="Currency pattern" value={rules.currency_pattern} mono />
        )}
        {rules.type_pattern && <RuleRow label="Type pattern" value={rules.type_pattern} mono />}
        {rules.type_default && <RuleRow label="Type default" value={rules.type_default} />}
      </div>
    </div>
  );
}

function RuleRow({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="flex items-start px-6 py-4 gap-8">
      <span className="text-xs font-medium text-on-surface-variant w-36 shrink-0 mt-0.5">
        {label}
      </span>
      <span
        className={`text-sm break-all leading-relaxed ${mono ? "font-mono text-on-surface/80" : "text-on-surface"}`}
      >
        {value}
      </span>
    </div>
  );
}

// ─── Stats Panel ──────────────────────────────────────────────────────────────

function StatsPanel({ templateId }: { templateId: string }) {
  const { data, isLoading, error } = useQuery({
    queryKey: ["template-stats", templateId],
    queryFn: () => fetchStats(templateId),
  });

  if (isLoading)
    return (
      <div className="grid grid-cols-3 gap-4">
        {[1, 2, 3].map((i) => (
          <div key={i} className="bg-surface-lowest rounded-2xl h-24 animate-pulse" />
        ))}
      </div>
    );

  if (error)
    return (
      <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
        Failed to load stats.
      </div>
    );
  if (!data) return null;

  return (
    <div className="space-y-8">
      <div className="grid grid-cols-3 gap-4">
        <StatCard label="Total parsed" value={data.total_parsed.toLocaleString()} />
        <StatCard label="Correction rate" value={`${(data.correction_rate * 100).toFixed(1)}%`} />
        <StatCard label="Rejection rate" value={`${(data.rejection_rate * 100).toFixed(1)}%`} />
        <StatCard label="Failures (7d)" value={data.failures_7d.toLocaleString()} />
        <StatCard label="Failures (30d)" value={data.failures_30d.toLocaleString()} />
      </div>

      {data.recent_failures.length > 0 && (
        <div className="bg-surface-lowest rounded-2xl overflow-hidden">
          <div className="px-6 py-4 border-b border-outline-variant/10">
            <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
              Recent Failures
            </p>
          </div>
          <div className="divide-y divide-outline-variant/10">
            {data.recent_failures.map((f) => (
              <div key={f.id} className="px-6 py-4">
                <div className="flex items-center gap-3 mb-2">
                  <span className="text-xs font-mono bg-error-container text-on-error-container px-2 py-0.5 rounded-md">
                    {f.error_type}
                  </span>
                  <span className="text-xs text-on-surface-variant">
                    {new Date(f.created_at).toLocaleString("en-GB")}
                  </span>
                </div>
                <p className="text-sm text-on-surface leading-relaxed">{f.error_message}</p>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="bg-surface-lowest rounded-2xl px-6 py-6">
      <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant mb-3">
        {label}
      </p>
      <p className="text-2xl font-semibold text-primary tabular">{value}</p>
    </div>
  );
}

// ─── Primitives ───────────────────────────────────────────────────────────────

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <span className="block text-xs font-medium tracking-widest uppercase text-on-surface-variant">
        {label}
      </span>
      {children}
    </div>
  );
}

function Input({
  type,
  value,
  onChange,
  required,
}: {
  type: string;
  value: string;
  onChange: (v: string) => void;
  required?: boolean;
}) {
  return (
    <input
      type={type}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      required={required}
      className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:outline-none focus:ring-2 focus:ring-primary/20"
    />
  );
}

function Shell({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-surface">
      <Nav />
      <main className="max-w-5xl mx-auto px-8 py-12">{children}</main>
    </div>
  );
}
