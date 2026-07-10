import { MetaRow } from "@/components/ui/MetaRow";
import type { Submission } from "@/types";
import { EmailsSection } from "./EmailsSection";

export function ReadOnlyView({ submission }: { submission: Submission }) {
  return (
    <div className="space-y-8 animate-enter stagger-2">
      {submission.reviewed_at && (
        <div className="bg-surface-lowest rounded-2xl px-6 py-5 space-y-3">
          <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant">
            Review details
          </p>
          <div className="space-y-2">
            {submission.reviewed_by_email && (
              <MetaRow label="Reviewed by" value={submission.reviewed_by_email} />
            )}
            <MetaRow label="Reviewed at" value={formatDate(submission.reviewed_at)} />
            {submission.rejection_reason && (
              <MetaRow label="Rejection reason" value={submission.rejection_reason} />
            )}
          </div>
        </div>
      )}

      {submission.emails.length > 0 && <EmailsSection emails={submission.emails} />}
    </div>
  );
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
