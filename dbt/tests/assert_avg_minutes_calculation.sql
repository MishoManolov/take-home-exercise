/*
  This test checks that the average daily minutes over the past 7 days (avg_daily_minutes_7d)
  is correctly calculated as the total minutes over the past 7 days (minutes_7d) divided by the
  number of active days in that period (active_days_7d). The test will fail if there is a
  significant discrepancy between the reported average and the calculated average, indicating
  a potential issue in the calculation logic.
*/

{{ config(severity='error', tags=['data_quality', 'business_logic']) }}

SELECT
    customer_id,
    report_date,
    CASE
        WHEN abs(avg_daily_minutes_7d - (minutes_7d / active_days_7d)) > 0.01 THEN FALSE
        ELSE TRUE
    END AS 7day_avg_minutes_consistent,
    CASE
        WHEN abs(avg_daily_minutes_30d - (minutes_30d / active_days_30d)) > 0.01 THEN FALSE
        ELSE TRUE
    END AS 30day_avg_minutes_consistent,
    avg_daily_minutes_7d,
    (minutes_7d / active_days_7d) AS calculated_avg
FROM {{ ref('rpt_usage_trend') }}
WHERE 7day_avg_minutes_consistent = FALSE OR 30day_avg_minutes_consistent = FALSE