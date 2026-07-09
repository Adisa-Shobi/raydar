import { useState } from "react";
import { Field } from "@/components/ui/Field";

export function RejectModal({
  isPending,
  error,
  onClose,
  onConfirm,
}: {
  isPending: boolean;
  error?: string;
  onClose: () => void;
  onConfirm: (reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/30">
      <div className="bg-surface w-full max-w-md rounded-2xl shadow-xl space-y-5 p-6">
        <div className="space-y-1">
          <p className="text-base font-semibold text-on-surface">Reject submission</p>
          <p className="text-sm text-on-surface-variant">
            Explain why this submission cannot be approved. The submitter will see this reason.
          </p>
        </div>
        <Field label="Rejection reason">
          <textarea
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            rows={4}
            placeholder="Explain why this submission cannot be approved…"
            className="w-full bg-surface-high rounded-xl px-4 py-3 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:outline-none focus:ring-2 focus:ring-primary/20 resize-y"
          />
        </Field>
        {error && (
          <p className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-2.5">
            {error}
          </p>
        )}
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={() => onConfirm(reason)}
            disabled={isPending || !reason.trim()}
            className="bg-error text-white text-sm font-medium px-5 py-2.5 rounded-xl disabled:opacity-50 hover:bg-error/90 transition-colors"
          >
            {isPending ? "Rejecting…" : "Confirm rejection"}
          </button>
          <button
            type="button"
            onClick={onClose}
            disabled={isPending}
            className="text-sm text-on-surface-variant hover:text-on-surface"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}
