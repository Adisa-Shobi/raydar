"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { Nav } from "@/components/Nav";
import { STATUS_LABELS, STATUS_STYLES } from "@/lib/submission-status";
import type { SubmissionListResponse } from "@/types";

const LIMIT = 20;

type SortField = "submitted_at" | "bank_name" | "transaction_type";

async function fetchSubmissions(
  sort: SortField,
  order: "asc" | "desc",
  offset: number
): Promise<SubmissionListResponse> {
  const params = new URLSearchParams({
    sort,
    order,
    limit: String(LIMIT),
    offset: String(offset),
  });
  const res = await fetch(`/api/submissions?${params}`);
  if (!res.ok) throw new Error("Failed to load submissions");
  return res.json();
}

const STAGGER = ["stagger-1", "stagger-2", "stagger-3", "stagger-4", "stagger-5", "stagger-6"];

export default function SubmissionsPage() {
  const [sort, setSort] = useState<SortField>("submitted_at");
  const [order, setOrder] = useState<"asc" | "desc">("desc");
  const [offset, setOffset] = useState(0);

  const { data, isLoading, error } = useQuery({
    queryKey: ["submissions", sort, order, offset],
    queryFn: () => fetchSubmissions(sort, order, offset),
  });

  function toggleSort(field: SortField) {
    if (sort === field) {
      setOrder((o) => (o === "asc" ? "desc" : "asc"));
    } else {
      setSort(field);
      setOrder("desc");
    }
    setOffset(0);
  }

  const total = data?.total ?? 0;
  const hasNext = offset + LIMIT < total;
  const hasPrev = offset > 0;

  return (
    <div className="min-h-screen bg-surface">
      <Nav />

      <main className="max-w-4xl mx-auto px-8 py-12">
        <div className="flex items-end justify-between mb-10">
          <div>
            <p className="text-xs font-medium tracking-widest uppercase text-on-surface-variant mb-1.5">
              Template Submissions
            </p>
            <h1 className="text-3xl font-semibold text-primary">
              {data ? `${total} submission${total !== 1 ? "s" : ""}` : "Submissions"}
            </h1>
          </div>

          {/* Sort controls */}
          <div className="flex items-center gap-2">
            {(["submitted_at", "bank_name", "transaction_type"] as SortField[]).map((f) => (
              <button
                key={f}
                type="button"
                onClick={() => toggleSort(f)}
                className={`text-xs px-3 py-1.5 rounded-lg transition-colors ${
                  sort === f
                    ? "bg-primary text-on-primary"
                    : "bg-surface-high text-on-surface-variant hover:text-on-surface"
                }`}
              >
                {f === "submitted_at" ? "Date" : f === "bank_name" ? "Bank" : "Type"}
                {sort === f && (order === "asc" ? " ↑" : " ↓")}
              </button>
            ))}
          </div>
        </div>

        {isLoading && (
          <div className="space-y-3">
            {[1, 2, 3].map((i) => (
              <div key={i} className="bg-surface-lowest rounded-2xl h-20 animate-pulse" />
            ))}
          </div>
        )}

        {error && (
          <div className="text-sm text-on-error-container bg-error-container rounded-xl px-4 py-3">
            Failed to load submissions.
          </div>
        )}

        {data && data.submissions.length === 0 && (
          <div className="text-center py-24 space-y-4">
            <p className="text-2xl font-semibold text-primary">No pending submissions</p>
            <p className="text-sm text-on-surface-variant">
              Template submissions from contributors will appear here.
            </p>
          </div>
        )}

        {data && data.submissions.length > 0 && (
          <>
            <div className="space-y-2">
              {data.submissions.map((s, i) => (
                <Link
                  key={s.id}
                  href={`/submissions/${s.id}`}
                  className={`group flex items-center justify-between bg-surface-lowest rounded-2xl px-6 py-5 hover:bg-surface-low transition-colors animate-enter ${STAGGER[Math.min(i, STAGGER.length - 1)]}`}
                >
                  <div className="flex items-center gap-5 min-w-0">
                    <div className="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center shrink-0">
                      <span className="text-sm font-semibold text-primary">
                        {s.bank_name.charAt(0).toUpperCase()}
                      </span>
                    </div>
                    <div className="min-w-0">
                      <p className="font-semibold text-primary truncate">{s.bank_name}</p>
                      <p className="text-xs text-on-surface-variant mt-0.5 capitalize">
                        {s.transaction_type}
                      </p>
                    </div>
                  </div>

                  <div className="flex items-center gap-5 shrink-0 ml-4">
                    <span className="text-xs text-on-surface-variant tabular hidden sm:block">
                      {formatDate(s.submitted_at)}
                    </span>
                    <span
                      className={`text-xs font-medium px-2.5 py-1 rounded-lg ${STATUS_STYLES[s.status]}`}
                    >
                      {STATUS_LABELS[s.status]}
                    </span>
                  </div>
                </Link>
              ))}
            </div>

            {(hasPrev || hasNext) && (
              <div className="flex items-center gap-4 mt-8">
                <button
                  type="button"
                  onClick={() => setOffset((o) => Math.max(0, o - LIMIT))}
                  disabled={!hasPrev}
                  className="text-xs text-on-surface-variant hover:text-on-surface disabled:opacity-30"
                >
                  ← Previous
                </button>
                <span className="text-xs text-outline">
                  {offset + 1}–{Math.min(offset + LIMIT, total)} of {total}
                </span>
                <button
                  type="button"
                  onClick={() => setOffset((o) => o + LIMIT)}
                  disabled={!hasNext}
                  className="text-xs text-on-surface-variant hover:text-on-surface disabled:opacity-30"
                >
                  Next →
                </button>
              </div>
            )}
          </>
        )}
      </main>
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
