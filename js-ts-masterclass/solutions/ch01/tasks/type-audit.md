# Type audit answer

| Value | typeof | Truthy? |
|---|---|---|
| 0 | number | no |
| empty string | string | no |
| false | boolean | no |
| null | object | no |
| undefined | undefined | no |
| NaN | number | no |
| 0n | bigint | no |
| {} | object | yes |

Null's typeof result is historical. Truthiness is separate from type classification.
