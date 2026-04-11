"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

export function Nav() {
  const router = useRouter();
  const [signOutError, setSignOutError] = useState(false);

  async function handleSignOut() {
    setSignOutError(false);
    const res = await fetch("/api/auth", { method: "DELETE" });
    if (res.ok) {
      router.push("/login");
    } else {
      setSignOutError(true);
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
      <div className="flex items-center gap-3">
        {signOutError && (
          <span className="text-xs text-on-error-container bg-error-container px-2.5 py-1 rounded-lg">
            Sign out failed
          </span>
        )}
        <button
          type="button"
          onClick={handleSignOut}
          className="text-xs tracking-wide text-on-surface-variant hover:text-on-surface"
        >
          Sign out
        </button>
      </div>
    </header>
  );
}
