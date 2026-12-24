# Exercise answer: malformed semantic tool result

Reject the result despite valid JSON because the invoice ID is unknown or unauthorized and completeness is not proven after truncation. Do not display it as evidence or call a broader tool. Return a safe validation/authorization status and correlation ID; record tool/version, requested scope, result count/limit state, and error category without raw restricted data. Ask the owner to correct authorization or request a bounded lookup; preserve abstention until evidence is complete.
