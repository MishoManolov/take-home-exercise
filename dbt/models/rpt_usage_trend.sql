{{
    config(
        materialized='incremental',
        unique_key='REPORT_DATE',
        incremental_strategy='delete+insert'
    )
}}

/*
    rpt_usage_trend
    ===============
    Daily usage trend report with 7-day and 30-day rolling metrics per customer.

    Joins usage events to customer and subscription data to compute engagement
    trends over time. Normalizes telemetry from multiple source applications
    before aggregation.

    Grain: one row per customer per product per report_date
    Incremental strategy: delete+insert on REPORT_DATE
*/


-- ─── CTE 1: Source usage events ─────────────────────────────────
-- Pulls raw telemetry from daily_usage_events.
-- NOTE: minutes_active comes directly from source — review whether
-- all source apps report this field the same way.

WITH source_usage AS (

    SELECT
        event_id,
        customer_id,
        event_date,
        source_app,
        product,
        minutes_active,
        sessions,
        features_used

    FROM {{ source('raw', 'daily_usage_events') }}

    {% if is_incremental() %}
        WHERE event_date >= (SELECT MAX(report_date) FROM {{ this }})
    {% endif %}

),


-- ─── CTE 2: Source customers with subscriptions ─────────────────
-- TODO: Join customers to subscriptions to get customer details alongside
-- their subscription info. You'll need:
--   - customer_id, customer_name, region (normalized to uppercase)
--   - product (from the subscription)
--   - Handle customers with multiple subscriptions appropriately
--
-- Reference: see rpt_subscription_summary.sql for the join pattern.

source_customers AS (

    -- YOUR IMPLEMENTATION HERE

    SELECT
        c.customer_id,
        c.customer_name,
        UPPER(c.region) AS region,
        s.product
    FROM {{ source('raw', 'customers') }} c
    JOIN {{ source('raw', 'subscriptions') }} s
        ON c.customer_id = s.customer_id
    WHERE s.status = 'active'  -- Only consider active subscriptions

),


-- ─── CTE 3: Final aggregation ──────────────────────────────────
-- TODO: Join source_usage to source_customers and compute:
--   - minutes_daily, sessions_daily (daily totals per customer)
--   - minutes_7d, sessions_7d, active_days_7d (7-day rolling window)
--   - minutes_30d, sessions_30d, active_days_30d (30-day rolling window)
--   - avg_daily_minutes_7d, avg_daily_minutes_30d (rolling averages)
--
-- Use window functions (SUM ... OVER, COUNT ... OVER) with appropriate
-- PARTITION BY and frame clauses for the rolling calculations.
-- Use the safe_divide macro from macros/ for any division.
--
-- Validate your output against expected_outputs/rpt_usage_trend.csv

final AS (

    -- YOUR IMPLEMENTATION HERE

    SELECT
        sc.customer_id,
        sc.customer_name,
        sc.region,
        sc.product,
        su.event_date AS report_date,

        -- Daily totals
        SUM(su.minutes_active) AS minutes_daily,
        SUM(su.sessions) AS sessions_daily,

        -- 7-day rolling metrics
        SUM(SUM(su.minutes_active)) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
        ) AS minutes_7d,

        SUM(SUM(su.sessions)) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
        ) AS sessions_7d,

        COUNT(DISTINCT su.event_date) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
        ) AS active_days_7d,

        -- 30-day rolling metrics
        SUM(SUM(su.minutes_active)) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 29 PRECEDING AND CURRENT ROW
        ) AS minutes_30d,

        SUM(SUM(su.sessions)) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 29 PRECEDING AND CURRENT ROW
        ) AS sessions_30d,

        COUNT(DISTINCT su.event_date) OVER (
            PARTITION BY sc.customer_id
            ORDER BY su.event_date
            ROWS BETWEEN 29 PRECEDING AND CURRENT ROW
        ) AS active_days_30d,

        -- Rolling averages (using safe_divide)
        {{ safe_divide(
            "SUM(SUM(su.minutes_active)) OVER (PARTITION BY sc.customer_id ORDER BY su.event_date ROWS BETWEEN 6 PRECEDING AND CURRENT ROW)",
            "COUNT(DISTINCT su.event_date) OVER (PARTITION BY sc.customer_id ORDER BY su.event_date ROWS BETWEEN 6 PRECEDING AND CURRENT ROW)"
        ) }} AS avg_daily_minutes_7d,

        {{ safe_divide(
            "SUM(SUM(su.minutes_active)) OVER (PARTITION BY sc.customer_id ORDER BY su.event_date ROWS BETWEEN 29 PRECEDING AND CURRENT ROW)",
            "COUNT(DISTINCT su.event_date) OVER (PARTITION BY sc.customer_id ORDER BY su.event_date ROWS BETWEEN 29 PRECEDING AND CURRENT ROW)"
        ) }} AS avg_daily_minutes_30d
    FROM source_usage su
    JOIN source_customers sc
        ON su.customer_id = sc.customer_id
    GROUP BY
        sc.customer_id,
        sc.customer_name,
        sc.region,
        sc.product,
        su.event_date
)

SELECT * FROM final
