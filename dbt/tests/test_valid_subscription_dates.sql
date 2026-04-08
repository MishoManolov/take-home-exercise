/*
    test_valid_subscription_dates
    =============================
    Flags subscriptions with a start_date in the future that are marked as active.

    Why this matters:
    A subscription shouldn't be active before its start_date. This typically
    indicates a data entry error or a timezone issue in the source system.
    We use WARN severity because it requires investigation — the subscription
    may be legitimately pre-provisioned, but it should be verified.

    Recommended action:
    Confirm with the subscription management system whether the record was
    intentionally created with a future start date. If not, escalate to
    the source data team.
*/

{{ config(severity='warn', tags=['data_quality', 'business_logic']) }}

SELECT
    subscription_id,
    customer_id,
    product,
    start_date,
    status,
    'FUTURE_START_DATE_ACTIVE'      AS issue_type,
    'Verify with subscription system; may be pre-provisioned or data entry error'
                                    AS recommended_action

FROM {{ ref('subscriptions') }}

WHERE start_date > CURRENT_DATE
  AND status = 'active'
