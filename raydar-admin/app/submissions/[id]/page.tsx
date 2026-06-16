"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import DOMPurify from "dompurify";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useReducer, useRef, useState } from "react";
import { Nav } from "@/components/Nav";
import { STATUS_LABELS, STATUS_STYLES } from "@/lib/submission-status";
import {
  ALL_TX_TYPES,
  type ApproveInput,
  type Category,
  type Region,
  type Submission,
  type SubmissionEmail,
  type Template,
  type TemplateListResponse,
  type TestResult,
} from "@/types";

// ─── Fetchers ─────────────────────────────────────────────────────────────────

async function fetchSubmission(id: string): Promise<Submission> {
  const res = await fetch(`/api/submissions/${id}`);
  if (!res.ok) throw new Error("Not found");
  return res.json();
}

async function fetchTemplatesBySender(senderEmail: string): Promise<Template[]> {
  const params = new URLSearchParams({ bank_email: senderEmail });
  const res = await fetch(`/api/templates?${params}`);
  if (!res.ok) return [];
  const data: TemplateListResponse = await res.json();
  return data.templates ?? [];
}

async function fetchRegions(): Promise<Region[]> {
  const res = await fetch("/api/templates/regions");
  if (!res.ok) return [];
  const data = await res.json();
  return (data.regions ?? []).map((r: { Code: string; Name: string }) => ({
    code: r.Code,
    name: r.Name,
  }));
}

async function fetchCategories(): Promise<Category[]> {
  const res = await fetch("/api/categories");
  if (!res.ok) return [];
  const data = await res.json();
  return data.categories ?? [];
}

// ─── Types ────────────────────────────────────────────────────────────────────

type TxType = (typeof ALL_TX_TYPES)[number];

// ─── Page ─────────────────────────────────────────────────────────────────────

export default function SubmissionDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const {
    data: submission,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["submission", id],
    queryFn: () => fetchSubmission(id),
  });

  if (isLoading)
    return (
      <Shell>
        <div className="space-y-4">
          <div className="h-8 w-48 bg-surface-high rounded-xl animate-pulse" />
          <div className="h-4 w-32 bg-surface-high rounded-lg animate-pulse" />
        </div>
      </Shell>
    );

  if (error || !submission)
    return (
      <Shell>
        <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
          Submission not found.{" "}
          <Link href="/submissions" className="underline">
            Back to submissions
          </Link>
        </div>
      </Shell>
    );

  return (
    <div className="min-h-screen bg-surface">
      <Nav />
      <main className="max-w-5xl mx-auto px-8 py-12 space-y-10">
        {/* Header */}
        <div className="animate-enter stagger-1">
          <Link
            href="/submissions"
            className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
          >
            ← Submissions
          </Link>
          <div className="flex items-start justify-between mt-3">
            <div>
              <h1 className="text-3xl font-semibold text-primary">{submission.bank_name}</h1>
              <p className="text-xs text-outline mt-1">
                Submitted {formatDate(submission.submitted_at)}
              </p>
            </div>
            <div className="flex items-center gap-2 mt-1">
              <span className="text-xs font-medium px-3 py-1.5 rounded-lg bg-surface-high text-on-surface-variant capitalize">
                Declared: {submission.transaction_type}
              </span>
              <span
                className={`text-xs font-medium px-3 py-1.5 rounded-lg ${STATUS_STYLES[submission.status]}`}
              >
                {STATUS_LABELS[submission.status]}
              </span>
            </div>
          </div>
        </div>

        {/* Non-pending read-only view */}
        {submission.status !== "pending" && <ReadOnlyView submission={submission} />}

        {/* Pending review view */}
        {submission.status === "pending" && <ReviewView submission={submission} />}
      </main>
    </div>
  );
}

// ─── Read-only view (approved / rejected) ────────────────────────────────────

function ReadOnlyView({ submission }: { submission: Submission }) {
  return (
    <div className="space-y-8 animate-enter stagger-2">
      {submission.reviewed_at && (
        <div className="bg-surface-lowest rounded-2xl px-6 py-5 space-y-3">
          <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
            Review details
          </p>
          <div className="space-y-2">
            {submission.reviewed_by_email && (
              <MetaRow label="Reviewed by" value={submission.reviewed_by_email} />
            )}
            <MetaRow label="Reviewed at" value={formatDate(submission.reviewed_at)} />
            {submission.rejection_reason && (
              <MetaRow label="Rejection reason" value={submission.rejection_reason} />
            )}
          </div>
        </div>
      )}

      {submission.emails.length > 0 && <EmailsSection emails={submission.emails} />}
    </div>
  );
}

// ─── Form state ───────────────────────────────────────────────────────────────

type RulesFormState = {
  amountPattern: string;
  merchantType: string;
  merchantPattern: string;
  dateFormats: string;
  currency: string;
  currencyPattern: string;
  typePattern: string;
  typeDefault: string;
  logoUrl: string;
  categoryDefault: string;
  emailInput: string;
  selectedRegions: string[];
  selectedTypes: Set<TxType>;
};

type FormAction =
  | {
      type: "setField";
      field: keyof Omit<RulesFormState, "selectedRegions" | "selectedTypes">;
      value: string;
    }
  | { type: "toggleRegion"; code: string }
  | { type: "toggleType"; txType: TxType };

function initialFormState(senderEmail: string, declaredType?: string): RulesFormState {
  const initialTypes =
    declaredType && (ALL_TX_TYPES as readonly string[]).includes(declaredType)
      ? new Set([declaredType as TxType])
      : new Set(ALL_TX_TYPES);
  return {
    amountPattern: "",
    merchantType: "regex",
    merchantPattern: "",
    dateFormats: "",
    currency: "",
    currencyPattern: "",
    typePattern: "",
    typeDefault: "",
    logoUrl: "",
    categoryDefault: "",
    emailInput: senderEmail,
    selectedRegions: [],
    selectedTypes: initialTypes,
  };
}

function formReducer(state: RulesFormState, action: FormAction): RulesFormState {
  switch (action.type) {
    case "setField":
      return { ...state, [action.field]: action.value };
    case "toggleRegion":
      return {
        ...state,
        selectedRegions: state.selectedRegions.includes(action.code)
          ? state.selectedRegions.filter((r) => r !== action.code)
          : [...state.selectedRegions, action.code],
      };
    case "toggleType": {
      const next = new Set(state.selectedTypes);
      if (next.has(action.txType)) next.delete(action.txType);
      else next.add(action.txType);
      return { ...state, selectedTypes: next };
    }
  }
}

// ─── Active review view (pending) ────────────────────────────────────────────

function ReviewView({ submission }: { submission: Submission }) {
  const bankEmail = submission.emails[0]?.bank_email ?? "";
  const router = useRouter();
  const queryClient = useQueryClient();
  const [form, dispatch] = useReducer(
    formReducer,
    { bankEmail, declaredType: submission.transaction_type },
    ({ bankEmail, declaredType }) => initialFormState(bankEmail, declaredType)
  );
  const [emailIndex, setEmailIndex] = useState(0);
  const [showRejectModal, setShowRejectModal] = useState(false);

  const { data: regions } = useQuery({ queryKey: ["regions"], queryFn: fetchRegions });
  const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories });

  const { data: existingTemplates } = useQuery({
    queryKey: ["templates-by-sender", form.emailInput],
    queryFn: () => fetchTemplatesBySender(form.emailInput),
    enabled: form.emailInput.length > 0,
  });

  const coveredTypes = new Set(
    (existingTemplates ?? []).map((t) => t.transaction_type as TxType).filter(Boolean)
  );

  function buildRules() {
    return {
      amount_pattern: form.amountPattern,
      merchant_extraction: { type: form.merchantType, pattern: form.merchantPattern },
      date_formats: form.dateFormats
        .split("\n")
        .map((s) => s.trim())
        .filter(Boolean),
      ...(form.currency ? { currency: form.currency } : {}),
      ...(form.currencyPattern ? { currency_pattern: form.currencyPattern } : {}),
      ...(form.typePattern ? { type_pattern: form.typePattern } : {}),
      ...(form.typeDefault ? { type_default: form.typeDefault } : {}),
    };
  }

  const invalidateSubmissions = () => queryClient.invalidateQueries({ queryKey: ["submissions"] });

  const testMutation = useMutation({
    mutationFn: async (): Promise<TestResult> => {
      const res = await fetch(`/api/submissions/${submission.id}/test`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email_index: emailIndex, rules: buildRules() }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data?.error?.message ?? "Test failed");
      return data;
    },
  });

  const approveMutation = useMutation({
    mutationFn: async (): Promise<{ templates: { id: string; transaction_type: string }[] }> => {
      const types = Array.from(form.selectedTypes).filter((t) => !coveredTypes.has(t));
      const payload: ApproveInput = {
        bank_email: form.emailInput,
        rules: buildRules(),
        types: types as TxType[],
        regions: form.selectedRegions,
        ...(form.logoUrl ? { logo_url: form.logoUrl } : {}),
        ...(form.categoryDefault ? { category_default: form.categoryDefault } : {}),
      };
      const res = await fetch(`/api/submissions/${submission.id}/approve`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data?.error?.message ?? "Approval failed");
      return data;
    },
    onSuccess: () => {
      invalidateSubmissions();
      router.push("/submissions");
    },
  });

  const rejectMutation = useMutation({
    mutationFn: async (reason: string) => {
      const res = await fetch(`/api/submissions/${submission.id}/reject`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ reason }),
      });
      if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        throw new Error(data?.error?.message ?? "Rejection failed");
      }
    },
    onSuccess: () => {
      setShowRejectModal(false);
      invalidateSubmissions();
      router.push("/submissions");
    },
  });

  return (
    <div className="space-y-10">
      {/* Sample emails */}
      <div className="animate-enter stagger-2">
        {submission.emails.length > 1 && (
          <div className="flex gap-2 mb-4">
            {submission.emails.map((email, i) => (
              <button
                key={email.id}
                type="button"
                onClick={() => setEmailIndex(i)}
                className={`text-xs px-3 py-1.5 rounded-lg transition-colors ${
                  emailIndex === i
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                Email {i + 1}
              </button>
            ))}
          </div>
        )}
        <EmailsSection emails={[submission.emails[emailIndex]].filter(Boolean)} />
      </div>

      {/* Provider metadata */}
      <section className="space-y-5 animate-enter stagger-3">
        <SectionHeading>Provider details</SectionHeading>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Bank email">
            <TextInput
              type="email"
              value={form.emailInput}
              onChange={(v) => dispatch({ type: "setField", field: "emailInput", value: v })}
              required
              placeholder="alerts@bank.com"
            />
          </Field>
          <Field label="Logo URL" optional>
            <TextInput
              value={form.logoUrl}
              onChange={(v) => dispatch({ type: "setField", field: "logoUrl", value: v })}
              placeholder="https://…"
            />
          </Field>
        </div>
        <Field label="Category default" optional>
          <select
            value={form.categoryDefault}
            onChange={(e) =>
              dispatch({ type: "setField", field: "categoryDefault", value: e.target.value })
            }
            className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/30 appearance-none"
          >
            <option value="">None</option>
            {(categories ?? []).map((c) => (
              <option key={c.id} value={c.name}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Regions">
          <div className="flex flex-wrap gap-2">
            {(regions ?? []).map((r) => {
              const active = form.selectedRegions.includes(r.code);
              return (
                <button
                  key={r.code}
                  type="button"
                  onClick={() => dispatch({ type: "toggleRegion", code: r.code })}
                  className={`text-sm px-3 py-1.5 rounded-lg transition-colors ${
                    active
                      ? "bg-primary text-on-primary"
                      : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                  }`}
                >
                  {r.name}
                </button>
              );
            })}
          </div>
        </Field>
      </section>

      {/* Parsing rules */}
      <section className="space-y-5 animate-enter stagger-4">
        <SectionHeading>Parsing rules</SectionHeading>
        <Field label="Amount pattern">
          <MonoInput
            value={form.amountPattern}
            onChange={(v) => dispatch({ type: "setField", field: "amountPattern", value: v })}
            required
            placeholder="e.g. [\d,]+\.\d{2}"
          />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Merchant extraction type">
            <select
              value={form.merchantType}
              disabled
              className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none appearance-none opacity-60 cursor-not-allowed"
            >
              <option value="regex">regex</option>
            </select>
          </Field>
          <Field label="Merchant pattern">
            <MonoInput
              value={form.merchantPattern}
              onChange={(v) => dispatch({ type: "setField", field: "merchantPattern", value: v })}
              required
              placeholder="e.g. at (.+)"
            />
          </Field>
        </div>
        <Field label="Date formats" optional hint="One format per line — e.g. 02 Jan 2006">
          <textarea
            value={form.dateFormats}
            onChange={(e) =>
              dispatch({ type: "setField", field: "dateFormats", value: e.target.value })
            }
            rows={3}
            placeholder={"02 Jan 2006\n2006-01-02"}
            className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm font-mono text-on-surface placeholder:text-on-surface-variant/50 focus:outline-none focus:ring-2 focus:ring-primary/30 resize-y"
          />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Currency" optional>
            <TextInput
              value={form.currency}
              onChange={(v) => dispatch({ type: "setField", field: "currency", value: v })}
              placeholder="e.g. GBP"
            />
          </Field>
          <Field label="Currency pattern" optional>
            <MonoInput
              value={form.currencyPattern}
              onChange={(v) => dispatch({ type: "setField", field: "currencyPattern", value: v })}
              placeholder="e.g. ([A-Z]{3})"
            />
          </Field>
        </div>
        <Field label="Type pattern" optional hint="Regex to detect credit/debit/reversal from body">
          <MonoInput
            value={form.typePattern}
            onChange={(v) => dispatch({ type: "setField", field: "typePattern", value: v })}
            placeholder="e.g. (debit|credit|reversal)"
          />
        </Field>
        <Field
          label="Type default"
          optional
          hint="Fallback used during test — each approved template's default is fixed to its own type"
        >
          <select
            value={form.typeDefault}
            onChange={(e) =>
              dispatch({ type: "setField", field: "typeDefault", value: e.target.value })
            }
            className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/30 appearance-none"
          >
            <option value="">None</option>
            {ALL_TX_TYPES.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
        </Field>
      </section>

      {/* Transaction types */}
      <section className="space-y-4 animate-enter stagger-5">
        <SectionHeading>Transaction types</SectionHeading>

        {coveredTypes.size > 0 && (
          <p className="text-xs text-on-surface-variant bg-surface-lowest rounded-xl px-4 py-3">
            Templates already exist for{" "}
            <span className="font-medium">{[...coveredTypes].join(", ")}</span>. Those types are
            locked — only uncovered types will be created on approval.
          </p>
        )}

        <div className="flex gap-3">
          {ALL_TX_TYPES.map((t) => {
            const isCovered = coveredTypes.has(t);
            const isSelected = form.selectedTypes.has(t);
            return (
              <button
                key={t}
                type="button"
                onClick={() => {
                  if (!isCovered) dispatch({ type: "toggleType", txType: t });
                }}
                disabled={isCovered}
                className={`flex items-center gap-2 px-4 py-2.5 rounded-xl text-sm font-medium transition-colors ${
                  isCovered
                    ? "bg-surface-high text-outline cursor-not-allowed"
                    : isSelected
                      ? "bg-primary text-on-primary"
                      : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                <span className="capitalize">{t}</span>
                {isCovered && (
                  <span className="text-xs bg-surface-highest text-outline px-1.5 py-0.5 rounded-md">
                    Covered
                  </span>
                )}
              </button>
            );
          })}
        </div>
        {form.selectedTypes.size === 0 && (
          <p className="text-xs text-on-error-container bg-error-container rounded-lg px-3 py-2">
            Select at least one transaction type.
          </p>
        )}
      </section>

      {/* Test panel */}
      <section className="space-y-4 animate-enter stagger-6">
        <SectionHeading>Test rules</SectionHeading>
        <div className="grid grid-cols-[1fr_1fr] gap-8 items-start">
          <div className="space-y-4">
            <p className="text-sm text-on-surface-variant">
              Run the rules above against the selected sample email to verify extraction.
            </p>
            {testMutation.error && (
              <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
                {testMutation.error.message}
              </div>
            )}
            <button
              type="button"
              onClick={() => testMutation.mutate()}
              disabled={testMutation.isPending || !form.amountPattern || !form.merchantPattern}
              className="bg-surface-lowest border border-outline-variant text-on-surface text-sm font-medium px-5 py-2.5 rounded-xl hover:bg-surface-low disabled:opacity-50 transition-colors"
            >
              {testMutation.isPending ? "Testing…" : "Run test"}
            </button>
          </div>

          {testMutation.data ? (
            <TestResultCard result={testMutation.data} providerName={submission.bank_name} />
          ) : (
            <div className="flex flex-col items-center justify-center py-12 bg-surface-low rounded-2xl gap-2">
              <p className="text-sm text-on-surface-variant">No test result yet</p>
            </div>
          )}
        </div>
      </section>

      {/* Approve / Reject */}
      <div className="flex items-center gap-4 pt-4 border-t border-outline-variant/20 animate-enter stagger-6">
        <button
          type="button"
          onClick={() => approveMutation.mutate()}
          disabled={
            approveMutation.isPending ||
            Array.from(form.selectedTypes).filter((t) => !coveredTypes.has(t)).length === 0 ||
            !form.amountPattern ||
            !form.merchantPattern
          }
          className="bg-primary text-on-primary text-sm font-medium px-6 py-2.5 rounded-xl hover:bg-primary/90 disabled:opacity-50 transition-colors"
        >
          {approveMutation.isPending ? "Approving…" : "Approve"}
        </button>
        <button
          type="button"
          onClick={() => setShowRejectModal(true)}
          className="text-sm text-on-surface-variant hover:text-error transition-colors px-4 py-2.5"
        >
          Reject
        </button>
        {approveMutation.error && (
          <p className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-2.5">
            {approveMutation.error.message}
          </p>
        )}
      </div>

      {/* Reject modal */}
      {showRejectModal && (
        <RejectModal
          isPending={rejectMutation.isPending}
          error={rejectMutation.error?.message}
          onClose={() => setShowRejectModal(false)}
          onConfirm={(reason) => rejectMutation.mutate(reason)}
        />
      )}
    </div>
  );
}

// ─── Emails section ───────────────────────────────────────────────────────────

function EmailsSection({ emails }: { emails: SubmissionEmail[] }) {
  return (
    <div className="space-y-4">
      <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
        Sample email{emails.length !== 1 ? "s" : ""}
      </p>
      {emails.map((email, i) => (
        <EmailCard key={email?.id ?? i} email={email} />
      ))}
    </div>
  );
}

function EmailCard({ email }: { email: SubmissionEmail }) {
  const [viewMode, setViewMode] = useState<"raw" | "rendered">("raw");
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  function handleCopy() {
    navigator.clipboard.writeText(stripForwardedWrapper(email?.body ?? ""));
    setCopied(true);
    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => setCopied(false), 1500);
  }

  return (
    <div className="bg-surface-lowest rounded-2xl overflow-hidden">
      {/* Header: metadata + controls */}
      <div className="px-6 py-4 border-b border-outline-variant/10">
        <div className="flex items-start gap-4">
          {/* Left: metadata */}
          <div className="space-y-1 min-w-0 flex-1">
            {email?.bank_email && (
              <p className="text-xs text-on-surface-variant font-mono">From: {email.bank_email}</p>
            )}
            {email?.subject && (
              <p className="text-xs text-on-surface-variant">Subject: {email.subject}</p>
            )}
            {email?.received_at && (
              <p className="text-xs text-outline">{formatDate(email.received_at)}</p>
            )}
          </div>

          {/* Right: Raw / Rendered toggle + Copy */}
          <div className="flex items-center gap-3 shrink-0">
            <div className="flex rounded-lg overflow-hidden">
              <button
                type="button"
                onClick={() => setViewMode("raw")}
                className={`text-xs px-2.5 py-1 transition-colors ${
                  viewMode === "raw"
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                Raw
              </button>
              <button
                type="button"
                onClick={() => setViewMode("rendered")}
                className={`text-xs px-2.5 py-1 transition-colors ${
                  viewMode === "rendered"
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                Rendered
              </button>
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
            >
              {copied ? "Copied ✓" : "Copy"}
            </button>
          </div>
        </div>
      </div>

      {/* Body */}
      {viewMode === "raw" ? (
        <pre className="px-6 py-5 text-xs font-mono text-on-surface leading-relaxed overflow-x-auto whitespace-pre-wrap break-words">
          {email?.body ?? ""}
        </pre>
      ) : (
        <RenderedEmailBody html={email?.body ?? ""} />
      )}
    </div>
  );
}

function RenderedEmailBody({ html }: { html: string }) {
  const sanitized = DOMPurify.sanitize(html);
  const cls = "px-6 py-5 text-sm text-on-surface leading-relaxed overflow-x-auto max-w-none";
  // biome-ignore lint/security/noDangerouslySetInnerHtml: sanitized with DOMPurify
  return <div dangerouslySetInnerHTML={{ __html: sanitized }} className={cls} />;
}

// ─── Test result card ─────────────────────────────────────────────────────────

function TestResultCard({ result, providerName }: { result: TestResult; providerName: string }) {
  const confidence = result.confidence;
  const [confColor, confBar] =
    confidence >= 0.8
      ? ["text-confidence-high", "bg-confidence-high"]
      : confidence >= 0.5
        ? ["text-confidence-medium", "bg-confidence-medium"]
        : ["text-confidence-low", "bg-confidence-low"];

  const date = result.transaction_date
    ? new Date(result.transaction_date).toLocaleDateString("en-GB", {
        day: "numeric",
        month: "short",
        year: "numeric",
      })
    : "";

  return (
    <div className="animate-result bg-surface-lowest rounded-2xl overflow-hidden">
      <div className="bg-primary px-6 py-3.5">
        <p className="text-xs font-medium tracking-widest uppercase text-on-primary/50">
          {providerName}
        </p>
      </div>
      <div className="px-6 pt-6 pb-5">
        <div className="flex items-start justify-between gap-4">
          <div>
            <p className="text-3xl font-semibold text-primary tracking-tight tabular">
              {result.currency} {result.amount.toFixed(2)}
            </p>
            <p className="text-base text-on-surface mt-2">{result.merchant_name}</p>
            {date && <p className="text-sm text-on-surface-variant mt-0.5">{date}</p>}
          </div>
          {result.transaction_type && (
            <span className="text-xs font-medium bg-surface-high text-on-surface-variant px-2.5 py-1 rounded-lg mt-1 shrink-0">
              {result.transaction_type}
            </span>
          )}
        </div>
      </div>
      <div className="border-t border-outline-variant/10 px-6 py-5 space-y-3">
        {result.raw_merchant_name !== result.merchant_name && (
          <MetaRow label="Raw merchant" value={result.raw_merchant_name} mono />
        )}
        {result.description && <MetaRow label="Description" value={result.description} />}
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
  );
}

// ─── Primitives ───────────────────────────────────────────────────────────────

function MetaRow({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="flex items-start justify-between gap-4">
      <span className="text-xs text-on-surface-variant shrink-0 w-32">{label}</span>
      <span className={`text-xs text-on-surface text-right break-all ${mono ? "font-mono" : ""}`}>
        {value}
      </span>
    </div>
  );
}

function SectionHeading({ children }: { children: React.ReactNode }) {
  return (
    <p className="text-xs font-medium uppercase tracking-widest text-on-surface-variant pb-2 border-b border-outline-variant/20">
      {children}
    </p>
  );
}

function Field({
  label,
  optional,
  hint,
  children,
}: {
  label: string;
  optional?: boolean;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <div className="flex items-baseline gap-2">
        <span className="text-xs font-medium uppercase tracking-wide text-on-surface-variant">
          {label}
        </span>
        {optional && <span className="text-xs text-outline">optional</span>}
      </div>
      {hint && <p className="text-xs text-on-surface-variant">{hint}</p>}
      {children}
    </div>
  );
}

function TextInput({
  type = "text",
  value,
  onChange,
  required,
  placeholder,
}: {
  type?: string;
  value: string;
  onChange: (v: string) => void;
  required?: boolean;
  placeholder?: string;
}) {
  return (
    <input
      type={type}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      required={required}
      placeholder={placeholder}
      className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface placeholder:text-on-surface-variant/50 focus:outline-none focus:ring-2 focus:ring-primary/30"
    />
  );
}

function MonoInput({
  value,
  onChange,
  required,
  placeholder,
}: {
  value: string;
  onChange: (v: string) => void;
  required?: boolean;
  placeholder?: string;
}) {
  return (
    <input
      type="text"
      value={value}
      onChange={(e) => onChange(e.target.value)}
      required={required}
      placeholder={placeholder}
      className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm font-mono text-on-surface placeholder:text-on-surface-variant/50 focus:outline-none focus:ring-2 focus:ring-primary/30"
    />
  );
}

function RejectModal({
  isPending,
  error,
  onClose,
  onConfirm,
}: {
  isPending: boolean;
  error?: string;
  onClose: () => void;
  onConfirm: (reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/30">
      <div className="bg-surface w-full max-w-md rounded-2xl shadow-xl space-y-5 p-6">
        <div className="space-y-1">
          <p className="text-base font-semibold text-on-surface">Reject submission</p>
          <p className="text-sm text-on-surface-variant">
            Explain why this submission cannot be approved. The submitter will see this reason.
          </p>
        </div>
        <Field label="Rejection reason">
          <textarea
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            rows={4}
            placeholder="Explain why this submission cannot be approved…"
            className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y"
          />
        </Field>
        {error && (
          <p className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-2.5">
            {error}
          </p>
        )}
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={() => onConfirm(reason)}
            disabled={isPending || !reason.trim()}
            className="bg-error text-white text-sm font-medium px-5 py-2.5 rounded-xl disabled:opacity-50 hover:bg-error/90 transition-colors"
          >
            {isPending ? "Rejecting…" : "Confirm rejection"}
          </button>
          <button
            type="button"
            onClick={onClose}
            disabled={isPending}
            className="text-sm text-on-surface-variant hover:text-on-surface"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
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

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

// Best-effort: strips the Gmail forwarded-message wrapper divs (.gmail_attr,
// .gmail_extra) so the copy contains just the bank email's own HTML structure.
// Falls back to the original string if DOMParser is unavailable or throws.
function stripForwardedWrapper(html: string): string {
  if (typeof window === "undefined") return html;
  try {
    const doc = new DOMParser().parseFromString(html, "text/html");
    doc.querySelectorAll(".gmail_attr, .gmail_extra").forEach((el) => {
      el.remove();
    });
    return doc.body.innerHTML;
  } catch {
    return html;
  }
}
