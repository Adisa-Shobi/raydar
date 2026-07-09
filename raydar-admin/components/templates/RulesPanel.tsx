import type { ParsingRules } from "@/types";

export function RulesPanel({ rules }: { rules: ParsingRules }) {
  return (
    <div className="space-y-6 max-w-2xl">
      <div className="bg-surface-lowest rounded-2xl overflow-hidden">
        <div className="px-6 py-4 border-b border-outline-variant/10">
          <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
            Shared extraction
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
        </div>
      </div>

      <div className="bg-surface-lowest rounded-2xl overflow-hidden">
        <div className="px-6 py-4 border-b border-outline-variant/10">
          <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
            Type variants
          </p>
        </div>
        <div className="divide-y divide-outline-variant/10">
          {rules.variants.map((v) => (
            <div key={v.type} className="px-6 py-4 space-y-2">
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium capitalize text-on-surface">{v.type}</span>
                <span className="text-xs text-on-surface-variant font-mono">
                  {v.discriminator || "(fallback)"}
                </span>
              </div>
              {(v.amount_pattern ||
                v.merchant_extraction?.pattern ||
                (v.date_formats && v.date_formats.length > 0) ||
                v.currency ||
                v.currency_pattern) && (
                <div className="text-xs text-on-surface-variant space-y-1">
                  {v.amount_pattern && (
                    <p>
                      Amount override: <span className="font-mono">{v.amount_pattern}</span>
                    </p>
                  )}
                  {v.merchant_extraction?.pattern && (
                    <p>
                      Merchant override:{" "}
                      <span className="font-mono">{v.merchant_extraction.pattern}</span>
                    </p>
                  )}
                  {v.date_formats && v.date_formats.length > 0 && (
                    <p>
                      Date override: <span className="font-mono">{v.date_formats.join(" · ")}</span>
                    </p>
                  )}
                  {v.currency && (
                    <p>
                      Currency override: <span className="font-mono">{v.currency}</span>
                    </p>
                  )}
                  {v.currency_pattern && (
                    <p>
                      Currency pattern override:{" "}
                      <span className="font-mono">{v.currency_pattern}</span>
                    </p>
                  )}
                </div>
              )}
            </div>
          ))}
        </div>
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
