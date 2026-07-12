import type React from "react";
import { Nav } from "@/components/Nav";

export function Shell({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-surface">
      <Nav />
      <main className="max-w-5xl mx-auto px-8 py-12">{children}</main>
    </div>
  );
}
