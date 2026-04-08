/*
    test_active_users_lte_total
    ===========================
    Validates that active_users never exceeds total_users for any subscription.

    Why this matters:
    If active_users > total_users, it indicates a join fanout or aggregation error
    in the upstream data. This is a hard constraint — it should never happen, so
    any violation is an ERROR that blocks the pipeline.

    Recommended action:
    Investigate the source subscription records for the flagged customer. Check for
    duplicate joins or missing deduplication in the base model.
*/

{{ config(severity='error', tags=['data_quality', 'business_logic']) }}

SELECT
    subscription_id,
    customer_id,
    active_users,
    total_users,
    'ACTIVE_EXCEEDS_TOTAL'          AS issue_type,
    'Investigate source subscription data for join fanout or duplication'
                                    AS recommended_action

FROM {{ ref('subscriptions') }}

WHERE active_users > total_users
