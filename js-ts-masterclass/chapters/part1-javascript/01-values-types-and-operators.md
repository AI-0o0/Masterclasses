# 01 · Values, Types and Operators

## Overview

JavaScript variables hold values. Primitive values include number, string, boolean, bigint, symbol, null, and undefined. Objects are reference values. Operators can convert values implicitly. These rules are deterministic and explain many backend bugs. Money needs exact integer arithmetic rather than binary floating point.

## Learning objectives

- Classify values and explain typeof quirks.
- Predict coercion in equality, addition, and conditions.
- Explain IEEE-754, NaN, negative zero, safe integers, and BigInt.
- Use strict equality and Object.is intentionally.
- Test pure functions using node:test.

## Values and typeof

~~~text
JavaScript values
├── primitives: undefined, null, boolean, number, bigint, string, symbol
└── objects: ordinary objects, arrays, functions, Date, Map, and more
~~~

typeof is a small classification operator, not a schema validator. typeof null returns "object" for historical compatibility. Arrays are objects, while callable objects report "function".

<!-- source-file: solutions/ch01/examples/value-kinds/run.js -->
~~~js
console.log(typeof null);
console.log(typeof []);
console.log(typeof (() => {}));
console.log(null === undefined);
~~~

Expected output

~~~text
object
object
function
false
~~~

Why it works this way: the language specifies typeof results, including the legacy null case. Use Array.isArray for arrays and explicit comparisons for nullish values.

> **Common misconception** const prevents rebinding a variable. It does not freeze an object.

> **Idiomatic way** Use typeof for primitive checks and dedicated predicates for arrays and domain values.

### Task: type audit

Record typeof and truthiness for 0, empty string, false, null, undefined, NaN, 0n, and {}. Explain null's result. Hint: type and truthiness are separate questions. Difficulty: Easy. Reference: [type audit answer](../../solutions/ch01/tasks/type-audit.md).

## Type coercion and equality

When an operator requires a primitive, an object may be converted through ToPrimitive. Ordinary objects can use valueOf and toString. Plus first converts operands to primitives. If either primitive is a string, it concatenates. Otherwise it adds numbers. Minus converts both operands to numbers.

~~~text
object ── ToPrimitive ──► primitive operands
                            ├─ plus with string ─► concatenate
                            └─ numeric operator ─► convert and calculate
~~~

### Predict the output 1

<!-- source-file: solutions/ch01/examples/coercion-1/run.js -->
~~~js
console.log("10" - 2);
console.log("10" + 2);
~~~

<details><summary>Answer and reasoning</summary>

8, then 102. Minus converts both sides to numbers. Plus sees a string primitive, so 2 becomes "2" and concatenation happens.
</details>

### Predict the output 2

<!-- source-file: solutions/ch01/examples/coercion-2/run.js -->
~~~js
console.log([] == 0);
console.log([] + 1);
~~~

<details><summary>Answer and reasoning</summary>

true, then 1. The empty array becomes the empty string. Abstract equality converts that string to numeric zero. Plus sees a string and concatenates it with "1".
</details>

### Predict the output 3

<!-- source-file: solutions/ch01/examples/coercion-3/run.js -->
~~~js
console.log(false == "0");
console.log(null == undefined);
console.log("0" == 0);
console.log("0" == false);
~~~

<details><summary>Answer and reasoning</summary>

All are true. Boolean converts to number in abstract equality. Null and undefined have a special equality rule. A numeric string converts to number when compared to one. In the last expression false becomes zero, then "0" becomes zero.
</details>

This experiment exposes conversion and SameValue behavior.

<!-- source-file: solutions/ch01/examples/coercion-experiment/run.js -->
~~~js
const amount = {
  valueOf() { return 6; },
  toString() { return "toString:six"; },
};
console.log(amount + 1);
console.log(String(amount));
console.log(Object.is(NaN, NaN), Object.is(0, -0), NaN === NaN);
~~~

Expected output

~~~text
7
toString:six
true false false
~~~

Falsy values are false, 0, -0, 0n, empty string, null, undefined, and NaN. Objects are truthy, including empty arrays and objects. ?? falls back only for null and undefined. || falls back for any falsy left side.

> **Common misconception** An empty array is truthy. Truthiness does not inspect collection length.

> **Interview Question** What is abstract equality? **Model answer** It compares values after applying specification-defined conversions when their types differ. Strict equality avoids those conversions.

> **Interview Question** How does plus select string concatenation? **Model answer** It converts operands to primitives first. If either primitive is a string, it concatenates. Otherwise it performs numeric addition.

> **Interview Question** How does Object.is differ from strict equality? **Model answer** Object.is equates NaN with itself and distinguishes positive from negative zero.

### Task: explicit account-ID checks

Replace a truthiness check with a rule that accepts numeric zero and rejects missing values. Test 0, empty string, null, and undefined. Hint: decide whether an empty string is a valid ID before choosing ?? or a type check. Difficulty: Medium. Reference: [explicit checks answer](../../solutions/ch01/tasks/explicit-checks.md).

## Numbers, IEEE-754, and money

number uses IEEE-754 binary64. It stores a sign bit, exponent, and fraction/significand. Many decimal fractions repeat in binary, so their stored values are rounded. Integers are exactly distinguishable through Number.MAX_SAFE_INTEGER. BigInt stores arbitrary-size integers and cannot mix with number arithmetic without explicit conversion.

~~~text
binary64 = sign (1 bit) + exponent (11 bits) + fraction (52 bits)
0.1 has no finite binary fraction, so it is stored approximately.
~~~

### Predict the output 1

<!-- source-file: solutions/ch01/examples/numbers-1/run.js -->
~~~js
console.log(0.1 + 0.2);
console.log((0.1 + 0.2) === 0.3);
~~~

<details><summary>Answer and reasoning</summary>

0.30000000000000004 and false. Operands are rounded to binary64, and the result is rounded again. It is not the same stored value as 0.3.
</details>

### Predict the output 2

<!-- source-file: solutions/ch01/examples/numbers-2/run.js -->
~~~js
const top = Number.MAX_SAFE_INTEGER;
console.log(top + 1 === top + 2);
~~~

<details><summary>Answer and reasoning</summary>

true. At this magnitude binary64 spacing exceeds one, so the two mathematical integers round to the same representable number.
</details>

### Predict the output 3

<!-- source-file: solutions/ch01/examples/numbers-3/run.js -->
~~~js
const amount = 9007199254740993n;
console.log(amount + 1n);
console.log(Object.is(0, -0));
~~~

<details><summary>Answer and reasoning</summary>

9007199254740994n and false. BigInt arithmetic preserves the integer, and Object.is distinguishes signed zero even though 0 === -0 is true.
</details>

For money, keep integer minor units and currency metadata. Checked operations should reject overflow and currency mismatch. Do not calculate money in floating point and round later. JSON needs a boundary conversion because JSON.stringify cannot serialize a BigInt directly.

<!-- source-file: solutions/ch01/examples/money/run.js -->
~~~js
const cents = 1999n;
console.log(JSON.stringify({ currency: "USD", amountMinor: cents.toString() }));
~~~

Expected output

~~~text
{"currency":"USD","amountMinor":"1999"}
~~~

> **Warning** BigInt division truncates. Define rounding explicitly and serialize amounts as decimal strings.

> **Interview Question** Why is 0.1 + 0.2 not exactly 0.3? **Model answer** Binary64 cannot exactly represent many decimal fractions, so values are rounded.

> **Interview Question** What does Number.isSafeInteger guarantee? **Model answer** The integer is within a range where each adjacent integer has its own exact representation.

> **Interview Question** Why does BigInt not add to number? **Model answer** They have different precision semantics. Implicit conversion could lose information.

### Task: cents calculator

Add positive integer-cent strings and serialize the answer as a decimal string. Reject invalid digits and currency mismatch. Inputs 1200 and 799 USD produce amountMinor "1999". Hint: validate the entire string before BigInt conversion. Difficulty: Medium. Reference: [Unit converter project](../../solutions/ch01/project/README.md).

## Control flow and first test

Use explicit conditions when a business rule matters. Use optional chaining when a missing intermediate value is valid. Use ?? when only null or undefined means absent. node:test and node:assert/strict test pure code without a third-party runner.

<!-- source-file: solutions/ch01/examples/conversion/run.js -->
~~~js
import { convertKilometersToMiles } from "../../project/src/conversion.js";
console.log(convertKilometersToMiles(10));
~~~

Expected output

~~~text
6.213712
~~~

### Task: first test

Test zero, a standard conversion, negative input, and non-finite input. Keep argument parsing outside conversion logic. Difficulty: Medium. Reference: [Chapter 01 project](../../solutions/ch01/project/README.md).

## Chapter project: Unit converter CLI

### Goals and requirements

1. Convert kilometers to miles and miles to kilometers.
2. Accept exactly value, source unit, and target unit arguments.
3. Reject non-finite and negative values with a nonzero exit code.
4. Print six decimal places and the target unit.

Non-functional requirements: no runtime dependencies, pure conversion logic, stable formatting, node:test coverage, and clear errors.

### File tree and responsibilities

~~~text
ch01-unit-converter/
├── package.json
├── README.md
├── src/conversion.js
├── src/cli.js
└── test/conversion.test.js
~~~

- package.json defines ESM, engine, and start/test scripts. It must not depend on an arithmetic library.
- README.md documents usage and examples. It must not contain the conversion implementation.
- src/conversion.js exports convertDistance(value, from, to) and convertKilometersToMiles(value). It owns validation/math and must not read process.argv.
- src/cli.js exports main(argv) and formats output. It must not duplicate conversion constants.
- test/conversion.test.js covers valid and rejected inputs with node:test. It must not use network or timers.

### Build guide and acceptance

1. Define conversion factors in meters per unit.
2. Validate finite, nonnegative input.
3. Convert through meters and round for display.
4. Parse three CLI arguments and reject unsupported pairs.
5. Run tests and execute node src/cli.js 10 km mi.

Acceptance: npm test exits 0 and the CLI prints 10 km = 6.213712 mi. Stretch goals: Celsius/Fahrenheit support; --json output; inverse-rounding tests. Reference: [solutions/ch01/project](../../solutions/ch01/project/README.md).

## Recap

- typeof has quirks; use domain-specific checks.
- ToPrimitive may invoke object methods.
- Plus concatenates if a converted operand is a string.
- Truthiness differs from nullishness.
- number is binary64 and has a safe-integer boundary.
- Use BigInt minor units and JSON strings for money.
- node:test handles deterministic unit and process tests.

## Self-check quiz

1. Predict "8" + 2 and "8" - 2.
2. Why does typeof null return object?
3. How do ?? and || differ?
4. Why use BigInt minor units for money, and what must change for JSON?
5. Why can distinct integers compare equal above the safe range?

<details><summary>Answers</summary>

1. "82" and 6. Plus concatenates; minus converts to numbers.
2. It is a historic behavior retained for compatibility.
3. ?? handles null and undefined only; || handles all falsy values.
4. BigInt keeps integer arithmetic exact. Convert it to a decimal string for JSON.
5. Binary64 has a finite significand and cannot represent every consecutive integer at large magnitudes.
</details>

## Further reading

- [MDN: JavaScript data structures](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Data_structures)
- [MDN: Equality comparisons](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Equality_comparisons_and_sameness)
- [ECMAScript specification](https://tc39.es/ecma262/) — search ToPrimitive and follow OrdinaryToPrimitive.
- [javascript.info: Type conversions](https://javascript.info/type-conversions)
- [Node.js test runner](https://nodejs.org/api/test.html)
- [Node.js assert](https://nodejs.org/api/assert.html)
