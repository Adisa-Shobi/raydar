import DOMPurify from "dompurify";
import { useEffect, useRef, useState } from "react";
import type { SubmissionEmail } from "@/types";

export function EmailsSection({ emails }: { emails: SubmissionEmail[] }) {
  return (
    <div className="space-y-4">
      <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
        Sample email{emails.length !== 1 ? "s" : ""}
      </p>
      {emails.map((email, i) => (
        <EmailCard key={email?.id ?? i} email={email} />
      ))}
    </div>
  );
}

function EmailCard({ email }: { email: SubmissionEmail }) {
  const [viewMode, setViewMode] = useState<"raw" | "rendered">("raw");
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  function handleCopy() {
    navigator.clipboard.writeText(stripForwardedWrapper(email?.body ?? ""));
    setCopied(true);
    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => setCopied(false), 1500);
  }

  return (
    <div className="bg-surface-lowest rounded-2xl overflow-hidden">
      <div className="px-6 py-4 border-b border-outline-variant/10">
        <div className="flex items-start gap-4">
          <div className="space-y-1 min-w-0 flex-1">
            {email?.bank_email && (
              <p className="text-xs text-on-surface-variant font-mono">From: {email.bank_email}</p>
            )}
            {email?.subject && (
              <p className="text-xs text-on-surface-variant">Subject: {email.subject}</p>
            )}
            {email?.received_at && (
              <p className="text-xs text-outline">{formatDate(email.received_at)}</p>
            )}
          </div>
          <div className="flex items-center gap-3 shrink-0">
            <div className="flex rounded-lg overflow-hidden">
              <button
                type="button"
                onClick={() => setViewMode("raw")}
                className={`text-xs px-2.5 py-1 transition-colors ${
                  viewMode === "raw"
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                Raw
              </button>
              <button
                type="button"
                onClick={() => setViewMode("rendered")}
                className={`text-xs px-2.5 py-1 transition-colors ${
                  viewMode === "rendered"
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                Rendered
              </button>
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
            >
              {copied ? "Copied ✓" : "Copy"}
            </button>
          </div>
        </div>
      </div>
      {viewMode === "raw" ? (
        <pre className="px-6 py-5 text-xs font-mono text-on-surface leading-relaxed overflow-x-auto whitespace-pre-wrap break-words">
          {email?.body ?? ""}
        </pre>
      ) : (
        <RenderedEmailBody html={email?.body ?? ""} />
      )}
    </div>
  );
}

function RenderedEmailBody({ html }: { html: string }) {
  const sanitized = DOMPurify.sanitize(html);
  const cls = "px-6 py-5 text-sm text-on-surface leading-relaxed overflow-x-auto max-w-none";
  // biome-ignore lint/security/noDangerouslySetInnerHtml: sanitized with DOMPurify
  return <div dangerouslySetInnerHTML={{ __html: sanitized }} className={cls} />;
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

function stripForwardedWrapper(html: string): string {
  if (typeof window === "undefined") return html;
  try {
    const doc = new DOMParser().parseFromString(html, "text/html");
    doc.querySelectorAll(".gmail_attr, .gmail_extra").forEach((el) => {
      el.remove();
    });
    return doc.body.innerHTML;
  } catch {
    return html;
  }
}
