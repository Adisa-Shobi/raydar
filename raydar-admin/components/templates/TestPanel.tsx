import { useMutation } from "@tanstack/react-query";
import type React from "react";
import { useState } from "react";
import { TransactionCard } from "@/components/TransactionCard";
import { Field } from "@/components/ui/Field";
import { TextInput } from "@/components/ui/TextInput";
import type { Template, TestResult } from "@/types";

interface TestPayload {
  from: string;
  subject: string;
  body: string;
  received_at: string;
}

export function TestPanel({ template }: { template: Template }) {
  const [from, setFrom] = useState(template.bank_email);
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [receivedAt, setReceivedAt] = useState(() => {
    const now = new Date();
    now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
    return now.toISOString().slice(0, 16);
  });

  const testMutation = useMutation({
    mutationFn: async (payload: TestPayload): Promise<TestResult> => {
      const res = await fetch(`/api/templates/${template.id}/test`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data?.error?.message ?? "Test failed");
      return data;
    },
  });

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    testMutation.mutate({ from, subject, body, received_at: new Date(receivedAt).toISOString() });
  }

  return (
    <div className="grid grid-cols-[2fr_3fr] gap-10 items-start">
      {/* Form */}
      <form onSubmit={handleSubmit} className="space-y-5">
        <Field label="From">
          <TextInput type="email" value={from} onChange={setFrom} required />
        </Field>
        <Field label="Subject">
          <TextInput type="text" value={subject} onChange={setSubject} />
        </Field>
        <Field label="Email body">
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            required
            rows={12}
            placeholder="Paste the email body here…"
            className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm font-mono text-on-surface placeholder:text-on-surface-variant/40 focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y leading-relaxed"
          />
        </Field>
        <Field label="Received at">
          <input
            type="datetime-local"
            value={receivedAt}
            onChange={(e) => setReceivedAt(e.target.value)}
            className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm text-on-surface focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
        </Field>

        {testMutation.error && (
          <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            {testMutation.error.message}
          </div>
        )}

        <button
          type="submit"
          disabled={testMutation.isPending}
          className="w-full bg-primary text-on-primary text-sm font-medium py-3 rounded-xl hover:bg-primary/90 disabled:opacity-50 transition-colors"
        >
          {testMutation.isPending ? "Parsing…" : "Run test"}
        </button>
      </form>

      {/* Result */}
      {testMutation.data ? (
        <TransactionCard result={testMutation.data} providerName={template.provider_name} />
      ) : (
        <div className="flex flex-col items-center justify-center py-24 bg-surface-low rounded-2xl gap-3">
          <div className="w-10 h-10 rounded-xl bg-surface-high flex items-center justify-center">
            <span className="text-lg">⚡</span>
          </div>
          <p className="text-sm font-medium text-on-surface-variant">
            Run a test to parse an email
          </p>
          <p className="text-xs text-outline text-center max-w-[200px]">
            Paste an email body and see the extracted transaction
          </p>
        </div>
      )}
    </div>
  );
}
