-- 000002_create_reference_tables.up.sql
-- Reference tables for evolving enumerations.
-- Expanding the system (new currency, provider, payment method) is an INSERT, not a migration.

-- Supported currencies (ISO 4217)
CREATE TABLE supported_currencies (
    code           TEXT PRIMARY KEY,
    name           TEXT NOT NULL,
    symbol         TEXT NOT NULL,
    decimal_places SMALLINT NOT NULL,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO supported_currencies (code, name, symbol, decimal_places) VALUES
    ('USD', 'US Dollar',          '$',   2),
    ('EUR', 'Euro',               '€',   2),
    ('GBP', 'British Pound',      '£',   2),
    ('JPY', 'Japanese Yen',       '¥',   0),
    ('RWF', 'Rwandan Franc',      'RWF', 0),
    ('KES', 'Kenyan Shilling',    'KSh', 2),
    ('NGN', 'Nigerian Naira',     '₦',   2),
    ('ZAR', 'South African Rand', 'R',   2),
    ('CAD', 'Canadian Dollar',    'C$',  2),
    ('AUD', 'Australian Dollar',  'A$',  2),
    ('CHF', 'Swiss Franc',        'CHF', 2),
    ('CNY', 'Chinese Yuan',       '¥',   2),
    ('INR', 'Indian Rupee',       '₹',   2),
    ('BRL', 'Brazilian Real',     'R$',  2);

-- Email providers
CREATE TABLE email_providers (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    logo_url   TEXT NOT NULL DEFAULT '',
    is_active  BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO email_providers (code, name, logo_url) VALUES
    ('gmail',   'Gmail',             'https://upload.wikimedia.org/wikipedia/commons/thumb/7/7e/Gmail_icon_%282020%29.svg/512px-Gmail_icon_%282020%29.svg.png'),
    ('outlook', 'Microsoft Outlook', 'https://upload.wikimedia.org/wikipedia/commons/thumb/d/df/Microsoft_Office_Outlook_%282018%E2%80%93present%29.svg/512px-Microsoft_Office_Outlook_%282018%E2%80%93present%29.svg.png');

-- Parsing methods
CREATE TABLE parsing_methods (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO parsing_methods (code, name) VALUES
    ('template',   'Template Parser'),
    ('llm',        'LLM Extractor'),
    ('rule_based', 'Rule-Based Fallback');

-- Payment methods
CREATE TABLE payment_methods (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO payment_methods (code, name) VALUES
    ('credit',   'Credit Card'),
    ('debit',    'Debit Card'),
    ('transfer', 'Bank Transfer'),
    ('payment',  'Direct Payment'),
    ('unknown',  'Unknown');

-- Transaction types
CREATE TABLE transaction_types (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO transaction_types (code, name) VALUES
    ('debit',  'Debit'),
    ('credit', 'Credit');

-- Review statuses
CREATE TABLE review_statuses (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO review_statuses (code, name) VALUES
    ('pending',   'Pending Review'),
    ('approved',  'Approved'),
    ('corrected', 'User Corrected'),
    ('rejected',  'Rejected');

-- Transaction categories
CREATE TABLE transaction_categories (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE transaction_subcategories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES transaction_categories(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_subcategory UNIQUE (category_id, name)
);

CREATE INDEX idx_subcategory_category ON transaction_subcategories (category_id);

INSERT INTO transaction_categories (name) VALUES
    ('Food & Drink'),
    ('Transport'),
    ('Shopping'),
    ('Bills & Utilities'),
    ('Entertainment'),
    ('Health & Wellness'),
    ('Travel'),
    ('Income'),
    ('Groceries'),
    ('Subscriptions'),
    ('Housing & Rent'),
    ('Transfers & Payments');

-- Regions
CREATE TABLE regions (
    code       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO regions (code, name) VALUES
    ('east_africa',     'East Africa'),
    ('west_africa',     'West Africa'),
    ('central_africa',  'Central Africa'),
    ('southern_africa', 'Southern Africa'),
    ('north_africa',    'North Africa'),
    ('north_america',   'North America'),
    ('europe',          'Europe'),
    ('south_asia',      'South Asia'),
    ('east_asia',       'East Asia'),
    ('latin_america',   'Latin America'),
    ('global',          'Global');
