"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { VariantEditor, type VariantFormState } from "@/components/templates/VariantEditor";
import { Field } from "@/components/ui/Field";
import { MonoInput } from "@/components/ui/MonoInput";
import { SectionHeading } from "@/components/ui/SectionHeading";
import { TextInput } from "@/components/ui/TextInput";
import {
  ALL_TX_TYPES,
  type Category,
  type CreateTemplateInput,
  type Region,
  type Template,
  type TypeVariant,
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

type TxType = (typeof ALL_TX_TYPES)[number];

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

  const initialVariants: VariantFormState[] = (rules?.variants ?? []).map((v) => ({
    type: v.type,
    discriminatorMode:
      v.discriminator === undefined || v.discriminator === "" ? "fallback" : "pattern",
    discriminator: v.discriminator ?? "",
    overrideAmount: !!v.amount_pattern,
    amountPattern: v.amount_pattern ?? "",
    overrideMerchant: !!v.merchant_extraction?.pattern,
    merchantPattern: v.merchant_extraction?.pattern ?? "",
    overrideDate: !!(v.date_formats && v.date_formats.length > 0),
    dateFormats: v.date_formats?.join("\n") ?? "",
    overrideCurrency: !!v.currency,
    currency: v.currency ?? "",
    overrideCurrencyPattern: !!v.currency_pattern,
    currencyPattern: v.currency_pattern ?? "",
  }));

  const [variants, setVariants] = useState<VariantFormState[]>(
    initialVariants.length > 0
      ? initialVariants
      : [
          {
            type: "credit",
            discriminatorMode: "pattern",
            discriminator: "",
            overrideAmount: false,
            amountPattern: "",
            overrideMerchant: false,
            merchantPattern: "",
            overrideDate: false,
            dateFormats: "",
            overrideCurrency: false,
            currency: "",
            overrideCurrencyPattern: false,
            currencyPattern: "",
          },
        ]
  );

  const [activeTab, setActiveTab] = useState<TxType>(variants[0].type);
  const [isAddingType, setIsAddingType] = useState(false);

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
      variants: variants.map((v) => {
        const variantOut: TypeVariant = { type: v.type };
        if (v.discriminatorMode === "pattern") {
          variantOut.discriminator = v.discriminator;
        } else {
          delete variantOut.discriminator;
        }
        if (v.overrideAmount) variantOut.amount_pattern = v.amountPattern;
        if (v.overrideMerchant)
          variantOut.merchant_extraction = { type: "regex", pattern: v.merchantPattern };
        if (v.overrideDate)
          variantOut.date_formats = v.dateFormats
            .split("\n")
            .map((s) => s.trim())
            .filter(Boolean);
        if (v.overrideCurrency) variantOut.currency = v.currency;
        if (v.overrideCurrencyPattern) variantOut.currency_pattern = v.currencyPattern;
        return variantOut;
      }),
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

  const updateVariant = (type: TxType, field: keyof VariantFormState, value: string | boolean) => {
    setVariants((prev) => {
      let next = prev;
      if (field === "discriminatorMode" && value === "fallback") {
        next = prev.map((v) =>
          v.discriminatorMode === "fallback" && v.type !== type
            ? { ...v, discriminatorMode: "pattern" }
            : v
        );
      }
      return next.map((v) => (v.type === type ? { ...v, [field]: value } : v));
    });
  };

  const removeVariant = (type: TxType) => {
    if (variants.length <= 1) return;
    setVariants((prev) => {
      const next = prev.filter((v) => v.type !== type);
      if (activeTab === type) {
        setActiveTab(next[0].type);
      }
      return next;
    });
  };

  const addVariant = (type: TxType) => {
    setVariants((prev) => [
      ...prev,
      {
        type,
        discriminatorMode: "pattern",
        discriminator: "",
        overrideAmount: false,
        amountPattern: "",
        overrideMerchant: false,
        merchantPattern: "",
        overrideDate: false,
        dateFormats: "",
        overrideCurrency: false,
        currency: "",
        overrideCurrencyPattern: false,
        currencyPattern: "",
      },
    ]);
    setActiveTab(type);
    setIsAddingType(false);
  };

  const coveredTypes = new Set(variants.map((v) => v.type));
  const uncoveredTypes = ALL_TX_TYPES.filter((t) => !coveredTypes.has(t));
  const existingFallback = variants.find((v) => v.discriminatorMode === "fallback");
  const activeVariant = variants.find((v) => v.type === activeTab);

  const fallbackDisabled = existingFallback && existingFallback.type !== activeTab;
  const isFormValid =
    variants.every(
      (v) => v.discriminatorMode === "fallback" || v.discriminator.trim().length > 0
    ) && amountPattern;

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
        <SectionHeading>Shared extraction</SectionHeading>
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
          <Field label="Merchant pattern" optional>
            <MonoInput
              value={merchantPattern}
              onChange={setMerchantPattern}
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
      </section>

      {/* Type Variants */}
      <section className="space-y-0">
        <div className="flex items-center justify-between pb-2 mb-4 border-b border-outline-variant/20">
          <SectionHeading>Type variants</SectionHeading>
        </div>

        <div className="flex flex-wrap items-center gap-2 mb-6">
          {variants.map((v) => (
            <button
              key={v.type}
              type="button"
              onClick={() => {
                setActiveTab(v.type);
                setIsAddingType(false);
              }}
              className={`flex items-center gap-2 px-4 py-2 rounded-t-xl border-b-2 font-medium text-sm transition-colors ${
                activeTab === v.type
                  ? "bg-surface-lowest border-primary text-primary"
                  : "border-transparent text-on-surface-variant hover:text-on-surface hover:bg-surface-lowest"
              }`}
            >
              <span className="capitalize">{v.type}</span>
              {v.discriminatorMode === "fallback" && (
                <span className="text-[10px] uppercase tracking-wider bg-surface-highest px-1.5 py-0.5 rounded opacity-70">
                  Fallback
                </span>
              )}
            </button>
          ))}
          {uncoveredTypes.length > 0 && (
            <div className="relative">
              <button
                type="button"
                onClick={() => setIsAddingType(!isAddingType)}
                className={`px-4 py-2 font-medium text-sm transition-colors rounded-t-xl border-b-2 ${
                  isAddingType
                    ? "bg-surface-lowest border-primary text-primary"
                    : "border-transparent text-on-surface-variant hover:text-on-surface hover:bg-surface-lowest"
                }`}
              >
                +
              </button>
              {isAddingType && (
                <div className="absolute top-full left-0 mt-1 bg-surface-lowest border border-outline-variant/30 rounded-xl shadow-lg z-10 p-2 min-w-[150px]">
                  {uncoveredTypes.map((t) => (
                    <button
                      key={t}
                      type="button"
                      onClick={() => addVariant(t)}
                      className="block w-full text-left px-3 py-2 text-sm hover:bg-surface-high rounded-lg capitalize"
                    >
                      {t}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>

        {activeVariant && (
          <VariantEditor
            activeVariant={activeVariant}
            variants={variants}
            updateVariant={updateVariant}
            removeVariant={removeVariant}
            fallbackDisabled={!!fallbackDisabled}
            inheritedAmountPattern={amountPattern}
            inheritedMerchantPattern={merchantPattern}
            inheritedCurrency={currency}
            inheritedCurrencyPattern={currencyPattern}
          />
        )}
      </section>

      {submitMutation.error && (
        <div className="text-sm text-on-error-container bg-error-container rounded-lg px-4 py-3">
          {submitMutation.error.message}
        </div>
      )}

      <div className="flex items-center gap-4">
        <button
          type="submit"
          disabled={submitMutation.isPending || !isFormValid}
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
