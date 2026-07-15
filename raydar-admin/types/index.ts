export interface MerchantExtraction {
  type: string;
  pattern: string;
}

export interface TypeVariant {
  type: TxType;
  discriminator?: string;
  amount_pattern?: string;
  merchant_extraction?: MerchantExtraction;
  date_formats?: string[];
  currency?: string;
  currency_pattern?: string;
}

export interface ParsingRules {
  amount_pattern: string;
  merchant_extraction: MerchantExtraction;
  date_formats?: string[];
  currency?: string;
  currency_pattern?: string;
  variants: TypeVariant[];
}

export interface Template {
  id: string;
  provider_name: string;
  bank_email: string;
  transaction_type?: string;
  version: number;
  is_current: boolean;
  is_published: boolean;
  category_default?: string;
  logo_url?: string;
  regions: string[];
  rules: ParsingRules;
  created_at: string;
}

export interface Pagination {
  cursor: string;
  has_more: boolean;
  limit: number;
}

export interface TemplateListResponse {
  templates: Template[];
  pagination: Pagination;
}

export interface TestResult {
  amount: string;
  currency: string;
  merchant_name: string;
  raw_merchant_name: string;
  transaction_date: string;
  transaction_type: string;
  description: string;
  category: string;
  payment_method: string;
  is_recurring: boolean;
  confidence: number;
}

export interface ParseFailure {
  id: string;
  email_message_id: string;
  error_type: string;
  error_message: string;
  created_at: string;
}

export interface TemplateStats {
  total_parsed: number;
  corrected: number;
  rejected: number;
  correction_rate: number;
  rejection_rate: number;
  failures_7d: number;
  failures_30d: number;
  recent_failures: ParseFailure[];
}

export interface Region {
  code: string;
  name: string;
}

export interface Category {
  id: string;
  name: string;
}

export interface AdminToken {
  token: string;
  expires_at: number;
}

export interface CreateTemplateInput {
  provider_name: string;
  bank_email: string;
  category_default?: string;
  logo_url?: string;
  regions: string[];
  rules: ParsingRules;
}

export interface UpdateTemplateInput {
  provider_name: string;
  category_default?: string;
  logo_url?: string;
  regions: string[];
  rules: ParsingRules;
}

export interface ApiError {
  code: string;
  message: string;
}

export interface SubmissionEmail {
  id: string;
  subject: string;
  body: string;
  bank_email: string;
  received_at: string | null;
}

export interface Submission {
  id: string;
  bank_name: string;
  transaction_type: string;
  status: "awaiting_forward" | "redacted_preview" | "pending" | "approved" | "rejected";
  submitted_at: string;
  reviewed_at: string | null;
  reviewed_by_email: string | null;
  rejection_reason: string | null;
  emails: SubmissionEmail[];
}

export interface SubmissionListResponse {
  submissions: Submission[];
  total: number;
}

export const ALL_TX_TYPES = ["debit", "credit", "reversal"] as const;
export type TxType = (typeof ALL_TX_TYPES)[number];

export interface ApproveInput {
  bank_email: string;
  logo_url?: string;
  category_default?: string;
  regions: string[];
  rules: ParsingRules;
}

export interface RejectInput {
  reason: string;
}

export interface TestRulesInput {
  email_index?: number;
  rules: ParsingRules;
}
