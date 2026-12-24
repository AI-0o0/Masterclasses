WITH active_invoice AS (
  SELECT invoice_no, gross_minor, currency
  FROM billing_invoice
  WHERE deleted_at IS NULL
), payment_totals AS (
  SELECT invoice_no, currency, SUM(settled_minor) AS settled_minor
  FROM payment_record
  WHERE status = 'settled'
  GROUP BY invoice_no, currency
)
SELECT i.invoice_no, i.currency, i.gross_minor,
       COALESCE(p.settled_minor, 0) AS settled_minor,
       i.gross_minor - COALESCE(p.settled_minor, 0) AS difference_minor,
       CASE WHEN p.invoice_no IS NULL THEN 'no_payment_row' ELSE 'observed_payment' END AS payment_state
FROM active_invoice AS i
LEFT JOIN payment_totals AS p
  ON p.invoice_no = i.invoice_no AND p.currency = i.currency
ORDER BY i.invoice_no;
