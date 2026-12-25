INSERT INTO events
WITH
    rand() % 100 AS weight,
    multiIf(weight < 55, 'view', weight < 80, 'click', weight < 92, 'add_to_cart',
            weight < 99, 'purchase', 'refund') AS kind
SELECT
    toDateTime('2026-09-01 00:00:00') + rand(1) % (91 * 86400),
    kind,
    1 + rand(2) % 100000,
    ['RU', 'KZ', 'AM', 'BY', 'GE', 'RS'][1 + rand(3) % 6],
    if(kind IN ('view', 'click'), 0, toDecimal64(exp(randNormal(6, 1)), 2))
FROM numbers(10000000);
