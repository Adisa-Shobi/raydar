import { Field } from "@/components/ui/Field";
import { MonoInput } from "@/components/ui/MonoInput";
import type { TxType } from "@/types";

export type VariantFormState = {
  type: TxType;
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

interface VariantEditorProps {
  activeVariant: VariantFormState;
  variants: VariantFormState[];
  updateVariant: (type: TxType, field: keyof VariantFormState, value: string | boolean) => void;
  removeVariant: (type: TxType) => void;
  fallbackDisabled: boolean;
  inheritedAmountPattern: string;
  inheritedMerchantPattern: string;
  inheritedCurrency: string;
  inheritedCurrencyPattern: string;
}

export function VariantEditor({
  activeVariant,
  variants,
  updateVariant,
  removeVariant,
  fallbackDisabled,
  inheritedAmountPattern,
  inheritedMerchantPattern,
  inheritedCurrency,
  inheritedCurrencyPattern,
}: VariantEditorProps) {
  return (
    <div className="bg-surface-lowest border border-outline-variant/30 rounded-xl rounded-tl-none p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-medium text-on-surface capitalize">
          {activeVariant.type} variant
        </h3>
        {variants.length > 1 && (
          <button
            type="button"
            onClick={() => removeVariant(activeVariant.type)}
            className="text-sm text-error hover:text-error/80 px-3 py-1.5 rounded-lg bg-error/10 hover:bg-error/20 transition-colors"
          >
            Remove variant
          </button>
        )}
      </div>

      <Field label="Recognize">
        <div className="space-y-3">
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="radio"
              name={`discriminatorMode-${activeVariant.type}`}
              checked={activeVariant.discriminatorMode === "pattern"}
              onChange={() => updateVariant(activeVariant.type, "discriminatorMode", "pattern")}
              className="text-primary focus:ring-primary"
            />
            Recognize by pattern
          </label>
          {activeVariant.discriminatorMode === "pattern" && (
            <div className="pl-6">
              <MonoInput
                value={activeVariant.discriminator}
                onChange={(v) => updateVariant(activeVariant.type, "discriminator", v)}
                placeholder="e.g. (?i)\bcredit\b"
                required
              />
            </div>
          )}
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="radio"
              name={`discriminatorMode-${activeVariant.type}`}
              checked={activeVariant.discriminatorMode === "fallback"}
              onChange={() => updateVariant(activeVariant.type, "discriminatorMode", "fallback")}
              className="text-primary focus:ring-primary"
            />
            Fallback (anything no other type matches)
            {fallbackDisabled && (
              <span className="text-xs text-on-surface-variant ml-2">
                (Will replace the other fallback)
              </span>
            )}
          </label>
        </div>
      </Field>

      <div className="space-y-4 pt-4 border-t border-outline-variant/20">
        <p className="text-xs font-medium uppercase tracking-wide text-on-surface-variant">
          Overrides
        </p>

        {/* Amount Override */}
        <div className="space-y-2">
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="checkbox"
              checked={activeVariant.overrideAmount}
              onChange={(e) =>
                updateVariant(activeVariant.type, "overrideAmount", e.target.checked)
              }
              className="rounded text-primary focus:ring-primary"
            />
            Override Amount
          </label>
          {activeVariant.overrideAmount ? (
            <div className="pl-6">
              <MonoInput
                value={activeVariant.amountPattern}
                onChange={(v) => updateVariant(activeVariant.type, "amountPattern", v)}
                placeholder="e.g. [\d,]+\.\d{2}"
              />
            </div>
          ) : (
            <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
              ⟳ inherited{" "}
              <span className="font-mono text-xs opacity-70">
                ({inheritedAmountPattern || "empty"})
              </span>
            </p>
          )}
        </div>

        {/* Merchant Override */}
        <div className="space-y-2">
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="checkbox"
              checked={activeVariant.overrideMerchant}
              onChange={(e) =>
                updateVariant(activeVariant.type, "overrideMerchant", e.target.checked)
              }
              className="rounded text-primary focus:ring-primary"
            />
            Override Merchant
          </label>
          {activeVariant.overrideMerchant ? (
            <div className="pl-6">
              <MonoInput
                value={activeVariant.merchantPattern}
                onChange={(v) => updateVariant(activeVariant.type, "merchantPattern", v)}
                placeholder="e.g. at (.+)"
              />
            </div>
          ) : (
            <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
              ⟳ inherited{" "}
              <span className="font-mono text-xs opacity-70">
                ({inheritedMerchantPattern || "empty"})
              </span>
            </p>
          )}
        </div>

        {/* Date Override */}
        <div className="space-y-2">
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="checkbox"
              checked={activeVariant.overrideDate}
              onChange={(e) => updateVariant(activeVariant.type, "overrideDate", e.target.checked)}
              className="rounded text-primary focus:ring-primary"
            />
            Override Date
          </label>
          {activeVariant.overrideDate ? (
            <div className="pl-6">
              <textarea
                value={activeVariant.dateFormats}
                onChange={(e) => updateVariant(activeVariant.type, "dateFormats", e.target.value)}
                rows={2}
                className="w-full bg-surface-high rounded-lg px-4 py-3 text-sm font-mono text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/30"
              />
            </div>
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
              checked={activeVariant.overrideCurrency}
              onChange={(e) =>
                updateVariant(activeVariant.type, "overrideCurrency", e.target.checked)
              }
              className="rounded text-primary focus:ring-primary"
            />
            Override Currency
          </label>
          {activeVariant.overrideCurrency ? (
            <div className="pl-6">
              <MonoInput
                value={activeVariant.currency}
                onChange={(v) => updateVariant(activeVariant.type, "currency", v)}
                placeholder="e.g. GBP"
              />
            </div>
          ) : (
            <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
              ⟳ inherited{" "}
              <span className="font-mono text-xs opacity-70">({inheritedCurrency || "empty"})</span>
            </p>
          )}
        </div>

        {/* Currency Pattern Override */}
        <div className="space-y-2">
          <label className="flex items-center gap-2 text-sm text-on-surface cursor-pointer">
            <input
              type="checkbox"
              checked={activeVariant.overrideCurrencyPattern}
              onChange={(e) =>
                updateVariant(activeVariant.type, "overrideCurrencyPattern", e.target.checked)
              }
              className="rounded text-primary focus:ring-primary"
            />
            Override Currency pattern
          </label>
          {activeVariant.overrideCurrencyPattern ? (
            <div className="pl-6">
              <MonoInput
                value={activeVariant.currencyPattern}
                onChange={(v) => updateVariant(activeVariant.type, "currencyPattern", v)}
                placeholder="e.g. ([A-Z]{3})"
              />
            </div>
          ) : (
            <p className="text-sm text-on-surface-variant pl-6 flex items-center gap-1">
              ⟳ inherited{" "}
              <span className="font-mono text-xs opacity-70">
                ({inheritedCurrencyPattern || "empty"})
              </span>
            </p>
          )}
        </div>
      </div>
    </div>
  );
}
