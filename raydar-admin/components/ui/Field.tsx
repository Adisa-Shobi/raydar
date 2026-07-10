import type React from "react";

export function Field({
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
