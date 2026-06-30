import type { Submission } from "@/types";

export const STATUS_STYLES: Record<Submission["status"], string> = {
  awaiting_forward: "bg-surface-high text-on-surface-variant",
  redacted_preview: "bg-blue-50 text-blue-700",
  pending: "bg-yellow-100 text-yellow-800",
  approved: "bg-emerald-100 text-emerald-800",
  rejected: "bg-red-100 text-red-700",
};

export const STATUS_LABELS: Record<Submission["status"], string> = {
  awaiting_forward: "Awaiting forward",
  redacted_preview: "Redacted preview",
  pending: "Pending review",
  approved: "Approved",
  rejected: "Rejected",
};
