import type React from "react";

export function SectionHeading({ children }: { children: React.ReactNode }) {
  return (
    <p className="text-xs font-medium uppercase tracking-widest text-on-surface-variant pb-2 border-b border-outline-variant/20">
      {children}
    </p>
  );
}
