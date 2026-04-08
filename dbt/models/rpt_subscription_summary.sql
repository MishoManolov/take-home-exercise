{{
    config(
        materialized='incremental',
        unique_key=['CUSTOMER_ID', 'REPORT_DATE'],
        incremental_strategy='delete+insert'
    )
}}

/*
    rpt_subscription_summary
    ========================
    Account-level subscription health snapshot. Joins customers to subscriptions
    to produce a daily summary of seat allocation and utilization.

    Grain: one row per customer per report_date
    Incremental strategy: delete+insert on REPORT_DATE (re-running a date replaces all rows)
*/

WITH source_customers AS (

    SELECT
        customer_id,
        customer_name,
        UPPER(region)  AS region,
        email,
        created_at

    FROM {{ source('raw', 'customers') }}

),

source_subscriptions AS (

    SELECT
        subscription_id,
        customer_id,
        product,
        seats,
        active_users,
        total_users,
        utilization_pct,
        start_date,
        status

    FROM {{ source('raw', 'subscriptions') }}
    WHERE status = 'active'

),

subscription_summary AS (

    SELECT
        s.customer_id,
        s.product,
        SUM(s.seats)                AS total_seats,
        SUM(s.active_users)         AS total_active_users,
        SUM(s.total_users)          AS total_users,
        CASE
            WHEN SUM(s.seats) > 0
            THEN ROUND(SUM(s.active_users) * 100.0 / SUM(s.seats), 1)
            ELSE NULL
        END                         AS utilization_pct,
        MIN(s.start_date)           AS earliest_start_date

    FROM source_subscriptions AS s
    GROUP BY s.customer_id, s.product

),

final AS (

    SELECT
        c.customer_id,
        CURRENT_DATE                AS report_date,
        c.customer_name,
        c.region,
        ss.product,
        ss.total_seats              AS seats,
        ss.total_active_users       AS active_users,
        ss.total_users,
        ss.utilization_pct

    FROM source_customers AS c
    INNER JOIN subscription_summary AS ss
        ON c.customer_id = ss.customer_id

)

SELECT * FROM final

{% if is_incremental() %}
    WHERE report_date >= (SELECT MAX(report_date) FROM {{ this }})
{% endif %}
