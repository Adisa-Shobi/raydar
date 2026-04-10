"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";

export function Nav() {
  const router = useRouter();

  async function handleSignOut() {
    const res = await fetch("/api/auth", { method: "DELETE" });
    if (res.ok) {
      router.push("/login");
    }
  }

  return (
    <header className="bg-surface-lowest px-8 py-5 flex items-center justify-between">
      <Link href="/templates" className="flex items-center gap-3">
        <span className="text-xs font-semibold tracking-[0.2em] uppercase text-primary">
          Raydar
        </span>
        <span className="w-px h-3 bg-outline-variant/40" />
        <span className="text-xs tracking-[0.15em] uppercase text-on-surface-variant">Admin</span>
      </Link>
      <button
        type="button"
        onClick={handleSignOut}
        className="text-xs tracking-wide text-on-surface-variant hover:text-on-surface"
      >
        Sign out
      </button>
    </header>
  );
}
