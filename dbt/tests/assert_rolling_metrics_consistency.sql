/*
  This test checks that the rolling metrics are consistent with each other.
  Specifically, it checks that:
    - The 30-day rolling total is always >= the 7-day rolling total
    - The 7-day rolling total is always >= the daily total
*/

{{ config(severity='error', tags=['data_quality', 'business_logic']) }}

-- The 30-day rolling total must always be >= the 7-day rolling total
-- and the 7-day rolling total must always be >= the daily total.
SELECT
    customer_id,
    report_date,
    CASE
        WHEN minutes_7d > minutes_30d OR minutes_daily > minutes_7d THEN FALSE
        ELSE TRUE
    END AS minutes_consistent,
    CASE
        WHEN sessions_7d > sessions_30d OR sessions_daily > sessions_7d THEN FALSE
        ELSE TRUE
    END AS sessions_consistent
FROM {{ ref('rpt_usage_trend') }}
WHERE minutes_consistent = FALSE
   OR sessions_consistent = FALSE