"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { use } from "react";
import { ReadOnlyView } from "@/components/submissions/ReadOnlyView";
import { ReviewView } from "@/components/submissions/ReviewView";
import { Shell } from "@/components/ui/Shell";
import { STATUS_LABELS, STATUS_STYLES } from "@/lib/submission-status";
import type { Submission } from "@/types";

async function fetchSubmission(id: string): Promise<Submission> {
  const res = await fetch(`/api/submissions/${id}`);
  if (!res.ok) throw new Error("Not found");
  return res.json();
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

export default function SubmissionDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const {
    data: submission,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["submission", id],
    queryFn: () => fetchSubmission(id),
  });

  if (isLoading)
    return (
      <Shell>
        <div className="space-y-4">
          <div className="h-8 w-48 bg-surface-high rounded-xl animate-pulse" />
          <div className="h-4 w-32 bg-surface-high rounded-lg animate-pulse" />
        </div>
      </Shell>
    );

  if (error || !submission)
    return (
      <Shell>
        <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
          Submission not found.{" "}
          <Link href="/submissions" className="underline">
            Back to submissions
          </Link>
        </div>
      </Shell>
    );

  return (
    <Shell>
      <div className="space-y-10">
        <div className="animate-enter stagger-1">
          <Link
            href="/submissions"
            className="text-xs text-on-surface-variant hover:text-on-surface transition-colors"
          >
            ← Submissions
          </Link>
          <div className="flex items-start justify-between mt-3">
            <div>
              <h1 className="text-3xl font-semibold text-primary">{submission.bank_name}</h1>
              <p className="text-xs text-outline mt-1">
                Submitted {formatDate(submission.submitted_at)}
              </p>
            </div>
            <div className="flex items-center gap-2 mt-1">
              <span className="text-xs font-medium px-3 py-1.5 rounded-lg bg-surface-high text-on-surface-variant capitalize">
                Declared: {submission.transaction_type}
              </span>
              <span
                className={`text-xs font-medium px-3 py-1.5 rounded-lg ${STATUS_STYLES[submission.status]}`}
              >
                {STATUS_LABELS[submission.status]}
              </span>
            </div>
          </div>
        </div>

        {submission.status !== "pending" && <ReadOnlyView submission={submission} />}
        {submission.status === "pending" && <ReviewView submission={submission} />}
      </div>
    </Shell>
  );
}
