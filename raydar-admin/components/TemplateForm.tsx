"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import {
  ALL_TX_TYPES,
  type Category,
  type CreateTemplateInput,
  type Region,
  type Template,
  type UpdateTemplateInput,
} from "@/types";

type Props = { mode: "create"; initial?: never } | { mode: "edit"; initial: Template };

async function fetchCategories(): Promise<{ categories: Category[] }> {
  const res = await fetch("/api/categories");
  if (!res.ok) throw new Error("Failed to load categories");
  return res.json();
}

async function fetchRegions(): Promise<{ regions: Region[] }> {
  const res = await fetch("/api/templates/regions");
  if (!res.ok) throw new Error("Failed to load regions");
  const data = await res.json();
  return {
    regions: data.regions.map((r: { Code: string; Name: string }) => ({
      code: r.Code,
      name: r.Name,
    })),
  };
}

export function TemplateForm({ mode, initial }: Props) {
  const router = useRouter();

  const [providerName, setProviderName] = useState(initial?.provider_name ?? "");
  const [bankEmail, setBankEmail] = useState(initial?.bank_email ?? "");
  const [logoUrl, setLogoUrl] = useState(initial?.logo_url ?? "");
  const [categoryDefault, setCategoryDefault] = useState(initial?.category_default ?? "");
  const [selectedRegions, setSelectedRegions] = useState<string[]>(initial?.regions ?? []);

  const rules = initial?.rules;
  const [amountPattern, setAmountPattern] = useState(rules?.amount_pattern ?? "");
  const [merchantType] = useState("regex");
  const [merchantPattern, setMerchantPattern] = useState(rules?.merchant_extraction?.pattern ?? "");
  const [dateFormats, setDateFormats] = useState(rules?.date_formats?.join("\n") ?? "");
  const [currency, setCurrency] = useState(rules?.currency ?? "");
  const [currencyPattern, setCurrencyPattern] = useState(rules?.currency_pattern ?? "");
  const [typePattern, setTypePattern] = useState(rules?.type_pattern ?? "");
  const [typeDefault, setTypeDefault] = useState(rules?.type_default ?? "");

  const { data: regionsData } = useQuery({
    queryKey: ["regions"],
    queryFn: fetchRegions,
  });

  const { data: categoriesData } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
  });

  const submitMutation = useMutation({
    mutationFn: async (payload: CreateTemplateInput | UpdateTemplateInput) => {
      const url = mode === "create" ? "/api/templates" : `/api/templates/${initial?.id}`;
      const method = mode === "create" ? "POST" : "PATCH";
      const res = await fetch(url, {
        method,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data?.error?.message ?? "Submission failed");
      return data as Template;
    },
    onSuccess: (data) => router.push(`/templates/${data.id}`),
  });

  function buildPayload(): CreateTemplateInput | UpdateTemplateInput {
    const rulesPayload = {
      amount_pattern: amountPattern,
      merchant_extraction: { type: merchantType, pattern: merchantPattern },
      date_formats: dateFormats
        .split("\n")
        .map((s) => s.trim())
        .filter(Boolean),
      ...(currency ? { currency } : {}),
      ...(currencyPattern ? { currency_pattern: currencyPattern } : {}),
      ...(typePattern ? { type_pattern: typePattern } : {}),
      ...(typeDefault ? { type_default: typeDefault } : {}),
    };

    if (mode === "create") {
      return {
        provider_name: providerName,
        bank_email: bankEmail,
        ...(logoUrl ? { logo_url: logoUrl } : {}),
        ...(categoryDefault ? { category_default: categoryDefault } : {}),
        regions: selectedRegions,
        rules: rulesPayload,
      } satisfies CreateTemplateInput;
    }

    return {
      provider_name: providerName,
      ...(logoUrl ? { logo_url: logoUrl } : {}),
      ...(categoryDefault ? { category_default: categoryDefault } : {}),
      regions: selectedRegions,
      rules: rulesPayload,
    } satisfies UpdateTemplateInput;
  }

  function toggleRegion(code: string) {
    setSelectedRegions((prev) =>
      prev.includes(code) ? prev.filter((r) => r !== code) : [...prev, code]
    );
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        submitMutation.mutate(buildPayload());
      }}
      className="space-y-10 max-w-2xl"
    >
      {/* Provider */}
      <section className="space-y-5">
        <SectionHeading>Provider</SectionHeading>
        <Field label="Provider name">
          <TextInput
            value={providerName}
            onChange={setProviderName}
            required
            placeholder="e.g. ACME Bank"
          />
        </Field>
        {mode === "create" && (
          <Field label="Bank email">
            <TextInput
              type="email"
              value={bankEmail}
              onChange={setBankEmail}
              required
              placeholder="alerts@acmebank.com"
            />
          </Field>
        )}
        <Field label="Logo URL" optional>
          <TextInput value={logoUrl} onChange={setLogoUrl} placeholder="https://…" />
        </Field>
        <Field label="Category default" optional>
          <select
            value={categoryDefault}
            onChange={(e) => setCategoryDefault(e.target.value)}
            className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/30 appearance-none"
          >
            <option value="">None</option>
            {categoriesData?.categories.map((c) => (
              <option key={c.id} value={c.name}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
      </section>

      {/* Regions */}
      <section className="space-y-4">
        <SectionHeading>Regions</SectionHeading>
        {regionsData ? (
          <div className="flex flex-wrap gap-2">
            {regionsData.regions.map((r) => {
              const active = selectedRegions.includes(r.code);
              return (
                <button
                  key={r.code}
                  type="button"
                  onClick={() => toggleRegion(r.code)}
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
        ) : (
          <p className="text-sm text-on-surface-variant">Loading regions…</p>
        )}
      </section>

      {/* Rules */}
      <section className="space-y-5">
        <SectionHeading>Parsing Rules</SectionHeading>
        <Field label="Amount pattern">
          <MonoInput
            value={amountPattern}
            onChange={setAmountPattern}
            required
            placeholder="e.g. [\d,]+\.\d{2}"
          />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Merchant extraction type">
            <select
              value={merchantType}
              disabled
              className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none appearance-none opacity-60 cursor-not-allowed"
            >
              <option value="regex">regex</option>
            </select>
          </Field>
          <Field label="Merchant pattern">
            <MonoInput
              value={merchantPattern}
              onChange={setMerchantPattern}
              required
              placeholder="e.g. at (.+)"
            />
          </Field>
        </div>
        <Field label="Date formats" optional hint="One format per line — e.g. 02 Jan 2006">
          <textarea
            value={dateFormats}
            onChange={(e) => setDateFormats(e.target.value)}
            rows={3}
            placeholder={"02 Jan 2006\n2006-01-02"}
            className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm font-mono text-on-surface placeholder:text-on-surface-variant/50 focus:outline-none focus:ring-2 focus:ring-primary/30 resize-y"
          />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Currency" optional>
            <TextInput value={currency} onChange={setCurrency} placeholder="e.g. GBP" />
          </Field>
          <Field label="Currency pattern" optional>
            <MonoInput
              value={currencyPattern}
              onChange={setCurrencyPattern}
              placeholder="e.g. ([A-Z]{3})"
            />
          </Field>
        </div>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Type pattern" optional>
            <MonoInput
              value={typePattern}
              onChange={setTypePattern}
              placeholder="e.g. (debit|credit)"
            />
          </Field>
          <Field label="Type default" optional>
            <select
              value={typeDefault}
              onChange={(e) => setTypeDefault(e.target.value)}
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
        </div>
      </section>

      {submitMutation.error && (
        <div className="text-sm text-on-error-container bg-error-container rounded-lg px-4 py-3">
          {submitMutation.error.message}
        </div>
      )}

      <div className="flex items-center gap-4">
        <button
          type="submit"
          disabled={submitMutation.isPending}
          className="bg-primary text-on-primary text-sm px-6 py-2.5 rounded-lg hover:bg-primary/90 disabled:opacity-50 transition-colors font-medium"
        >
          {submitMutation.isPending
            ? mode === "create"
              ? "Creating…"
              : "Saving…"
            : mode === "create"
              ? "Create template"
              : "Save changes"}
        </button>
        <button
          type="button"
          onClick={() => router.back()}
          className="text-sm text-on-surface-variant hover:text-on-surface transition-colors"
        >
          Cancel
        </button>
      </div>
    </form>
  );
}

// ─── Primitives ───────────────────────────────────────────────────────────────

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
