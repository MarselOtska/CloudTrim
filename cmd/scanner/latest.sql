-- Run with psql -v account=... as a restricted reporting role.
WITH latest AS (
 SELECT scan_id, observed_at, report FROM cloudtrim_scans
 WHERE account_id = :'account' ORDER BY observed_at DESC LIMIT 1
)
SELECT scan_id, observed_at, report->>'Partial' AS partial,
 report->'Missed' AS missed_regions, report->>'Unknown' AS unknown_prices,
 report->>'KnownUSDCents' AS known_monthly_usd_cents,
 report->'Rate' AS rate, report->'Findings' AS findings
FROM latest;
