ALTER TABLE transaction_categories ADD COLUMN description TEXT;

-- 'Other' left out (stays NULL) so it doesn't compete for genuine matches.
UPDATE transaction_categories AS c
SET description = v.description
FROM (VALUES
    ('Food & Drink',         'restaurants, cafes, dining, takeaway'),
    ('Transport',            'uber, taxi, flights, transit, fuel'),
    ('Shopping',             'ecommerce, retail, clothes, electronics'),
    ('Bills & Utilities',    'electricity, internet, water, gas, phone'),
    ('Entertainment',        'movies, games, events, hobbies'),
    ('Health & Wellness',    'pharmacy, hospital, gym, medical'),
    ('Travel',               'hotels, tours, visas, holidays'),
    ('Income',               'salary, refunds, deposits, wages'),
    ('Groceries',            'supermarkets, convenience stores, markets'),
    ('Subscriptions',        'netflix, spotify, saas, software'),
    ('Housing & Rent',       'rent, mortgage, maintenance, furniture'),
    ('Transfers & Payments', 'peer to peer transfer, money sent, money received, wallet top up')
) AS v(name, description)
WHERE c.name = v.name;
