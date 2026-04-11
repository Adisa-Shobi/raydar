"use client";

import { type CredentialResponse, GoogleLogin } from "@react-oauth/google";
import { useRouter } from "next/navigation";
import { useState } from "react";

export default function LoginPage() {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSuccess(response: CredentialResponse) {
    if (!response.credential) return;
    setLoading(true);
    setError(null);
    try {
      const res = await fetch("/api/auth/google", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ id_token: response.credential }),
      });
      if (res.ok) {
        router.push("/templates");
      } else {
        const data = await res.json();
        setError(data?.error?.message ?? "Authentication failed");
      }
    } catch {
      setError("Network error. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen flex">
      {/* Left — brand panel */}
      <div className="hidden lg:flex flex-col justify-between w-[45%] bg-primary px-14 py-12">
        <p className="text-xs font-medium tracking-widest uppercase text-on-primary/40">Raydar</p>
        <div className="space-y-4">
          <h1 className="text-4xl font-semibold text-on-primary leading-snug">
            Template
            <br />
            Management
          </h1>
          <p className="text-sm text-on-primary/50 leading-relaxed max-w-xs">
            Build and test email parsing rules for financial providers before they go live.
          </p>
        </div>
        <p className="text-xs text-on-primary/20">© {new Date().getFullYear()} Raydar</p>
      </div>

      {/* Right — sign in */}
      <div className="flex-1 flex items-center justify-center bg-surface-lowest px-8">
        <div className="w-full max-w-sm space-y-10">
          <div>
            <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant mb-3 lg:hidden">
              Raydar
            </p>
            <h2 className="text-2xl font-semibold text-primary">Sign in</h2>
            <p className="mt-1.5 text-sm text-on-surface-variant">
              Admin access only. Your email must be on the allowlist.
            </p>
          </div>

          {error && (
            <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
              {error}
            </div>
          )}

          <div className={loading ? "opacity-50 pointer-events-none" : ""}>
            <GoogleLogin
              onSuccess={handleSuccess}
              onError={() => setError("Google sign-in failed")}
              width="384"
            />
          </div>
        </div>
      </div>
    </div>
  );
}
