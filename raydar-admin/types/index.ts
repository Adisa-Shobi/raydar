export interface MerchantExtraction {
  type: string;
  pattern: string;
}

export interface ParsingRules {
  amount_pattern: string;
  merchant_extraction: MerchantExtraction;
  date_formats?: string[];
  currency?: string;
  currency_pattern?: string;
  type_pattern?: string;
  type_default?: string;
}

export interface Template {
  id: string;
  provider_name: string;
  sender_email: string;
  version: number;
  is_current: boolean;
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
  amount: number;
  currency: string;
  merchant_name: string;
  raw_merchant_name: string;
  transaction_date: string;
  transaction_type: string;
  description: string;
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
  sender_email: string;
  category_default?: string;
  logo_url?: string;
  regions: string[];
  rules: {
    amount_pattern: string;
    merchant_extraction: MerchantExtraction;
    date_formats: string[];
    currency?: string;
    currency_pattern?: string;
    type_pattern?: string;
    type_default?: string;
  };
}

export interface UpdateTemplateInput {
  provider_name: string;
  category_default?: string;
  logo_url?: string;
  regions: string[];
  rules: CreateTemplateInput["rules"];
}

export interface ApiError {
  code: string;
  message: string;
}
