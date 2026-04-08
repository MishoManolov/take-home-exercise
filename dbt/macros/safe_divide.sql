{#
    safe_divide(numerator, denominator, precision)
    ================================================
    Returns NULL when the denominator is zero or NULL, avoiding divide-by-zero errors.
    Rounds the result to the specified precision (default: 1 decimal place).

    Usage:
        {{ safe_divide('active_users', 'seats', 1) }}
        -- Produces: CASE WHEN seats > 0 THEN ROUND(active_users * 1.0 / seats, 1) ELSE NULL END
#}

{% macro safe_divide(numerator, denominator, precision=1) %}
    CASE
        WHEN {{ denominator }} > 0
        THEN ROUND({{ numerator }} * 1.0 / {{ denominator }}, {{ precision }})
        ELSE NULL
    END
{% endmacro %}
