import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useReducer, useRef, useState } from "react";
import { TransactionCard } from "@/components/TransactionCard";
import { Field } from "@/components/ui/Field";
import { MonoInput } from "@/components/ui/MonoInput";
import { SectionHeading } from "@/components/ui/SectionHeading";
import { TextInput } from "@/components/ui/TextInput";
import {
  ALL_TX_TYPES,
  type ApproveInput,
  type Submission,
  type Template,
  type TestResult,
  type TxType,
  type TypeVariant,
} from "@/types";
import { EmailsSection } from "./EmailsSection";
import { RejectModal } from "./RejectModal";

// --- Fetchers ---
async function fetchTemplateByBank(senderEmail: string): Promise<Template | null> {
  const params = new URLSearchParams({ email: senderEmail });
  const res = await fetch(`/api/templates/by-bank?${params}`);
  if (res.status === 404) return null;
  if (!res.ok) throw new Error("Failed to fetch template");
  return res.json();
}

async function fetchRegions(): Promise<{ code: string; name: string }[]> {
  const res = await fetch("/api/templates/regions");
  if (!res.ok) return [];
  const data = await res.json();
  return (data.regions ?? []).map((r: { Code: string; Name: string }) => ({
    code: r.Code,
    name: r.Name,
  }));
}

async function fetchCategories(): Promise<{ id: string; name: string }[]> {
  const res = await fetch("/api/categories");
  if (!res.ok) return [];
  const data = await res.json();
  return data.categories ?? [];
}

// --- Form State ---
type VariantFormState = {
  discriminatorMode: "pattern" | "fallback";
  discriminator: string;
  overrideAmount: boolean;
  amountPattern: string;
  overrideMerchant: boolean;
  merchantPattern: string;
  overrideDate: boolean;
  dateFormats: string;
  overrideCurrency: boolean;
  currency: string;
  overrideCurrencyPattern: boolean;
  currencyPattern: string;
};

type RulesFormState = {
  amountPattern: string;
  merchantType: string;
  merchantPattern: string;
  dateFormats: string;
  currency: string;
  currencyPattern: string;
  logoUrl: string;
  categoryDefault: string;
  emailInput: string;
  selectedRegions: string[];
  variant: VariantFormState;
};

type FormAction =
  | {
      type: "setField";
      field: keyof Omit<RulesFormState, "selectedRegions" | "variant">;
      value: string;
    }
  | { type: "toggleRegion"; code: string }
  | { type: "setVariantField"; field: keyof VariantFormState; value: string | boolean }
  | {
      type: "resetFromTemplate";
      template: Template | null;
      bankEmail: string;
      submissionType: TxType;
    };

function initialFormState(bankEmail: string): RulesFormState {
  return {
    amountPattern: "",
    merchantType: "regex",
    merchantPattern: "",
    dateFormats: "",
    currency: "",
    currencyPattern: "",
    logoUrl: "",
    categoryDefault: "",
    emailInput: bankEmail,
    selectedRegions: [],
    variant: {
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
    case "setVariantField":
      return {
        ...state,
        variant: { ...state.variant, [action.field]: action.value },
      };
    case "resetFromTemplate": {
      const t = action.template;
      if (!t) return initialFormState(action.bankEmail);
      const existingVariant = t.rules.variants.find((v) => v.type === action.submissionType);
      return {
        ...state,
        emailInput: action.bankEmail,
        logoUrl: t.logo_url ?? "",
        categoryDefault: t.category_default ?? "",
        selectedRegions: t.regions ?? [],
        amountPattern: t.rules.amount_pattern ?? "",
        merchantType: t.rules.merchant_extraction?.type ?? "regex",
        merchantPattern: t.rules.merchant_extraction?.pattern ?? "",
        dateFormats: t.rules.date_formats?.join("\n") ?? "",
        currency: t.rules.currency ?? "",
        currencyPattern: t.rules.currency_pattern ?? "",
        variant: existingVariant
          ? {
              discriminatorMode: existingVariant.discriminator ? "pattern" : "fallback",
              discriminator: existingVariant.discriminator ?? "",
              overrideAmount: !!existingVariant.amount_pattern,
              amountPattern: existingVariant.amount_pattern ?? "",
              overrideMerchant: !!existingVariant.merchant_extraction?.pattern,
              merchantPattern: existingVariant.merchant_extraction?.pattern ?? "",
              overrideDate: !!(
                existingVariant.date_formats && existingVariant.date_formats.length > 0
              ),
              dateFormats: existingVariant.date_formats?.join("\n") ?? "",
              overrideCurrency: !!existingVariant.currency,
              currency: existingVariant.currency ?? "",
              overrideCurrencyPattern: !!existingVariant.currency_pattern,
              currencyPattern: existingVariant.currency_pattern ?? "",
            }
          : state.variant,
      };
    }
  }
}

// --- Component ---
export function ReviewView({ submission }: { submission: Submission }) {
  const bankEmail = submission.emails[0]?.bank_email ?? "";
  const router = useRouter();
  const queryClient = useQueryClient();
  const [form, dispatch] = useReducer(formReducer, bankEmail, initialFormState);
  const [emailIndex, setEmailIndex] = useState(0);
  const [showRejectModal, setShowRejectModal] = useState(false);

  const { data: regions } = useQuery({ queryKey: ["regions"], queryFn: fetchRegions });
  const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories });

  const { data: existingTemplate, isLoading: isLoadingTemplate } = useQuery({
    queryKey: ["template-by-bank", form.emailInput],
    queryFn: () => fetchTemplateByBank(form.emailInput),
    enabled: form.emailInput.length > 0,
  });

  // Seed the form from the fetched template once per bank email. Guarding on
  // seededEmailRef (rather than re-seeding on every settle) stops a background
  // refetch - e.g. TanStack Query's default refetchOnWindowFocus - from
  // silently wiping edits the admin has already made.
  const seededEmailRef = useRef<string | null>(null);
  useEffect(() => {
    if (isLoadingTemplate || seededEmailRef.current === form.emailInput) return;
    seededEmailRef.current = form.emailInput;
    dispatch({
      type: "resetFromTemplate",
      template: existingTemplate ?? null,
      bankEmail: form.emailInput,
      submissionType: submission.transaction_type as TxType,
    });
  }, [existingTemplate, isLoadingTemplate, form.emailInput, submission.transaction_type]);

  const isFirstContribution = !existingTemplate;
  const coveredTypes = new Set(
    (existingTemplate?.rules.variants ?? []).map((v) => v.type as TxType)
  );
  const existingFallback = (existingTemplate?.rules.variants ?? []).find((v) => !v.discriminator);

  function buildRules() {
    const v = form.variant;
    const variantOut: TypeVariant = {
      type: submission.transaction_type as TxType,
    };
    if (v.discriminatorMode === "pattern") {
      variantOut.discriminator = v.discriminator;
    } else {
      // Explicit "" (not an omitted key) is what tells the backend merge to
      // clear a previously-set discriminator back to fallback — see diffVariant.
      variantOut.discriminator = "";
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

    return {
      amount_pattern: form.amountPattern,
      merchant_extraction: { type: form.merchantType, pattern: form.merchantPattern },
      date_formats: form.dateFormats
        .split("\n")
        .map((s) => s.trim())
        .filter(Boolean),
      ...(form.currency ? { currency: form.currency } : {}),
      ...(form.currencyPattern ? { currency_pattern: form.currencyPattern } : {}),
      variants: [variantOut],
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
    mutationFn: async (): Promise<{ templates: { id: string }[] }> => {
      const payload: ApproveInput = {
        bank_email: form.emailInput,
        rules: buildRules(),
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
      queryClient.invalidateQueries({ queryKey: ["template-by-bank", form.emailInput] });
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

      {/* Parsing rules (Base) */}
      <section className="space-y-5 animate-enter stagger-4">
        <SectionHeading>
          Shared extraction{" "}
          {isFirstContribution
            ? "(applies to every type unless overridden)"
            : "(inherited from this bank — edit on the template page)"}
        </SectionHeading>

        <div className={!isFirstContribution ? "opacity-75 pointer-events-none" : ""}>
          <Field label="Amount pattern">
            <MonoInput
              value={form.amountPattern}
              onChange={(v) => dispatch({ type: "setField", field: "amountPattern", value: v })}
              required
              placeholder="e.g. [\d,]+\.\d{2}"
            />
          </Field>
          <div className="grid grid-cols-2 gap-4 mt-4">
            <Field label="Merchant extraction type">
              <select
                value={form.merchantType}
                disabled
                className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm text-on-surface focus:outline-none appearance-none opacity-60 cursor-not-allowed"
              >
                <option value="regex">regex</option>
              </select>
            </Field>
            <Field label="Merchant pattern" optional>
              <MonoInput
                value={form.merchantPattern}
                onChange={(v) => dispatch({ type: "setField", field: "merchantPattern", value: v })}
                placeholder="e.g. at (.+)"
              />
            </Field>
          </div>
          <div className="mt-4">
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
          </div>
          <div className="grid grid-cols-2 gap-4 mt-4">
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
        </div>
      </section>

      {/* Type coverage map */}
      <section className="space-y-4 animate-enter stagger-5">
        <SectionHeading>Type coverage</SectionHeading>

        {!isFirstContribution && (
          <p className="text-xs text-on-surface-variant bg-surface-lowest rounded-xl px-4 py-3">
            This bank already covers{" "}
            <span className="font-medium">{[...coveredTypes].join(", ")}</span>. You're
            adding/updating the <span className="font-medium">{submission.transaction_type}</span>{" "}
            variant; the shared base is inherited.
          </p>
        )}

        <div className="space-y-4">
          {ALL_TX_TYPES.map((t) => {
            if (t === submission.transaction_type) {
              const fallbackDisabled = existingFallback && existingFallback.type !== t;
              return (
                <div key={t} className="border-2 border-primary rounded-xl p-4 space-y-4">
                  <div className="flex items-center justify-between">
                    <span className="font-medium capitalize text-primary">{t}</span>
                    <span className="text-xs font-medium bg-primary/10 text-primary px-2 py-1 rounded-md">
                      ● editing this submission
                    </span>
                  </div>

                  <Field label="Recognize">
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="radio"
                          name="discriminatorMode"
                          checked={form.variant.discriminatorMode === "pattern"}
                          onChange={() =>
                            dispatch({
                              type: "setVariantField",
                              field: "discriminatorMode",
                              value: "pattern",
                            })
                          }
                          className="text-primary focus:ring-primary"
                        />
                        Recognize by pattern
                      </label>
                      {form.variant.discriminatorMode === "pattern" && (
                        <div className="pl-6">
                          <MonoInput
                            value={form.variant.discriminator}
                            onChange={(v) =>
                              dispatch({
                                type: "setVariantField",
                                field: "discriminator",
                                value: v,
                              })
                            }
                            placeholder="e.g. (?i)\bcredit\b"
                          />
                        </div>
                      )}
                      <label
                        className={`flex items-center gap-2 text-sm ${fallbackDisabled ? "text-on-surface-variant cursor-not-allowed" : "text-on-surface cursor-pointer"}`}
                      >
                        <input
                          type="radio"
                          name="discriminatorMode"
                          checked={form.variant.discriminatorMode === "fallback"}
                          onChange={() =>
                            dispatch({
                              type: "setVariantField",
                              field: "discriminatorMode",
                              value: "fallback",
                            })
                          }
                          disabled={!!fallbackDisabled}
                          className="text-primary focus:ring-primary disabled:opacity-50"
                        />
                        Fallback (anything no other type matches)
                        {fallbackDisabled && (
                          <span className="text-xs text-error ml-2">
                            (Cannot override from here; edit the template instead)
                          </span>
                        )}
                      </label>
                    </div>
                  </Field>

                  <div className="space-y-3 pt-2 border-t border-outline-variant/20">
                    <p className="text-xs font-medium uppercase tracking-wide text-on-surface-variant">
                      Overrides
                    </p>

                    {/* Amount Override */}
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="checkbox"
                          checked={form.variant.overrideAmount}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "overrideAmount",
                              value: e.target.checked,
                            })
                          }
                          className="rounded text-primary focus:ring-primary"
                        />
                        Override Amount
                      </label>
                      {form.variant.overrideAmount ? (
                        <MonoInput
                          value={form.variant.amountPattern}
                          onChange={(v) =>
                            dispatch({ type: "setVariantField", field: "amountPattern", value: v })
                          }
                          placeholder="e.g. [\d,]+\.\d{2}"
                        />
                      ) : (
                        <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
                          ⟳ inherited{" "}
                          <span className="font-mono text-xs opacity-70">
                            ({form.amountPattern || "empty"})
                          </span>
                        </p>
                      )}
                    </div>

                    {/* Merchant Override */}
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="checkbox"
                          checked={form.variant.overrideMerchant}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "overrideMerchant",
                              value: e.target.checked,
                            })
                          }
                          className="rounded text-primary focus:ring-primary"
                        />
                        Override Merchant
                      </label>
                      {form.variant.overrideMerchant ? (
                        <MonoInput
                          value={form.variant.merchantPattern}
                          onChange={(v) =>
                            dispatch({
                              type: "setVariantField",
                              field: "merchantPattern",
                              value: v,
                            })
                          }
                          placeholder="e.g. at (.+)"
                        />
                      ) : (
                        <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
                          ⟳ inherited{" "}
                          <span className="font-mono text-xs opacity-70">
                            ({form.merchantPattern || "empty"})
                          </span>
                        </p>
                      )}
                    </div>

                    {/* Date Override */}
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="checkbox"
                          checked={form.variant.overrideDate}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "overrideDate",
                              value: e.target.checked,
                            })
                          }
                          className="rounded text-primary focus:ring-primary"
                        />
                        Override Date
                      </label>
                      {form.variant.overrideDate ? (
                        <textarea
                          value={form.variant.dateFormats}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "dateFormats",
                              value: e.target.value,
                            })
                          }
                          rows={2}
                          className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm font-mono text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/30"
                        />
                      ) : (
                        <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
                          ⟳ inherited
                        </p>
                      )}
                    </div>

                    {/* Currency Override */}
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="checkbox"
                          checked={form.variant.overrideCurrency}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "overrideCurrency",
                              value: e.target.checked,
                            })
                          }
                          className="rounded text-primary focus:ring-primary"
                        />
                        Override Currency
                      </label>
                      {form.variant.overrideCurrency ? (
                        <TextInput
                          value={form.variant.currency}
                          onChange={(v) =>
                            dispatch({ type: "setVariantField", field: "currency", value: v })
                          }
                          placeholder="e.g. GBP"
                        />
                      ) : (
                        <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
                          ⟳ inherited{" "}
                          <span className="font-mono text-xs opacity-70">
                            ({form.currency || "empty"})
                          </span>
                        </p>
                      )}
                    </div>

                    {/* Currency Pattern Override */}
                    <div className="space-y-2">
                      <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
                        <input
                          type="checkbox"
                          checked={form.variant.overrideCurrencyPattern}
                          onChange={(e) =>
                            dispatch({
                              type: "setVariantField",
                              field: "overrideCurrencyPattern",
                              value: e.target.checked,
                            })
                          }
                          className="rounded text-primary focus:ring-primary"
                        />
                        Override Currency pattern
                      </label>
                      {form.variant.overrideCurrencyPattern ? (
                        <MonoInput
                          value={form.variant.currencyPattern}
                          onChange={(v) =>
                            dispatch({
                              type: "setVariantField",
                              field: "currencyPattern",
                              value: v,
                            })
                          }
                          placeholder="e.g. ([A-Z]{3})"
                        />
                      ) : (
                        <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
                          ⟳ inherited{" "}
                          <span className="font-mono text-xs opacity-70">
                            ({form.currencyPattern || "empty"})
                          </span>
                        </p>
                      )}
                    </div>
                  </div>
                </div>
              );
            }

            const existingVariant = existingTemplate?.rules.variants.find((v) => v.type === t);
            if (existingVariant) {
              return (
                <div
                  key={t}
                  className="border border-outline-variant/30 bg-surface-lowest rounded-xl p-4 flex items-center justify-between"
                >
                  <div className="flex items-center gap-3">
                    <span className="font-medium capitalize text-on-surface">{t}</span>
                    <span className="text-xs text-on-surface-variant font-mono">
                      {existingVariant.discriminator || "(fallback)"}
                    </span>
                  </div>
                  <span className="text-xs font-medium text-on-surface-variant px-2 py-1 bg-surface-high rounded-md">
                    ✓ covered (read-only)
                  </span>
                </div>
              );
            }

            return (
              <div
                key={t}
                className="border border-outline-variant/10 rounded-xl p-4 flex items-center gap-3 opacity-50"
              >
                <span className="font-medium capitalize text-on-surface-variant">{t}</span>
                <span className="text-xs text-on-surface-variant">○ not covered</span>
              </div>
            );
          })}
        </div>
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
              disabled={testMutation.isPending || !form.amountPattern}
              className="bg-surface-lowest border border-outline-variant text-on-surface text-sm font-medium px-5 py-2.5 rounded-xl hover:bg-surface-low disabled:opacity-50 transition-colors"
            >
              {testMutation.isPending ? "Testing…" : "Run test"}
            </button>
          </div>

          {testMutation.data ? (
            <TransactionCard result={testMutation.data} providerName={submission.bank_name} />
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
            !form.amountPattern ||
            (form.variant.discriminatorMode === "pattern" && !form.variant.discriminator.trim())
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
