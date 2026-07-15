import type { TestResult } from "@/types";
import { MetaRow } from "./ui/MetaRow";

export function TransactionCard({
  result,
  providerName,
}: {
  result: TestResult;
  providerName: string;
}) {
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
    <div className="animate-result space-y-3 w-full">
      <div className="bg-surface-lowest rounded-2xl overflow-hidden shadow-sm">
        <div className="bg-primary px-6 py-3.5 flex items-center justify-between gap-4">
          <p className="text-xs font-medium tracking-widest uppercase text-on-primary/50">
            {providerName}
          </p>
          {result.transaction_type && (
            <p className="text-xs font-medium text-on-primary">
              classified as → <span className="capitalize">{result.transaction_type}</span> ✓
            </p>
          )}
        </div>
        <div className="px-6 pt-6 pb-5">
          <p className="text-3xl font-semibold text-primary tracking-tight tabular">
            {result.currency} {Number(result.amount).toFixed(2)}
          </p>
          <p className="text-base text-on-surface mt-2">{result.merchant_name}</p>
          {date && <p className="text-sm text-on-surface-variant mt-0.5">{date}</p>}
        </div>
        <div className="border-t border-outline-variant/10 px-6 py-5 space-y-3">
          <MetaRow label="Raw merchant" value={result.raw_merchant_name || "—"} mono />
          <MetaRow label="Description" value={result.description || "—"} />
          <MetaRow label="Category" value={result.category || "—"} />
          <MetaRow label="Payment method" value={result.payment_method || "—"} />
          <MetaRow label="Recurring" value={result.is_recurring ? "Yes" : "No"} />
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
