# 04 · Objects, Prototypes and Classes

## Overview

JavaScript objects own properties and delegate missing-property lookup through a prototype chain. Descriptors define how properties behave. Class syntax uses this same object model while adding constructor, inheritance, and private-field syntax. Clear ownership and copying rules prevent mutation and retention bugs in backend code.

## Learning objectives

- Explain descriptors, getters/setters, own properties, and prototype lookup.
- Trace new and distinguish an instance prototype from a constructor prototype property.
- Explain classes, private fields, static fields, and super.
- Choose among freeze, seal, preventExtensions, shallow copies, and structuredClone.
- Describe mark-and-sweep and common memory-retention sources.

## Descriptors and immutability

Data properties have value and writable attributes. Accessors have get and set functions. Both have enumerable and configurable flags. defineProperty defaults omitted flags to false. Assignment-created properties generally default to writable, enumerable, and configurable. preventExtensions blocks new own properties. seal also blocks reconfiguration and deletion. freeze also makes data properties non-writable. Each operation is shallow.

~~~text
read property
   │
   ├── own data descriptor ──► return its value
   ├── own accessor descriptor ─► call getter
   └── absent ────────────────► follow prototype link
~~~

### Predict the output 1

<!-- source-file: solutions/ch04/examples/descriptors-1/run.js -->
~~~js
const account = {};
Object.defineProperty(account, "id", { value: "ac-1" });
console.log(account.id, Object.keys(account).length);
~~~

<details><summary>Answer and reasoning</summary>

ac-1 and 0. The property exists but defineProperty made it non-enumerable because enumerable was omitted.
</details>

### Predict the output 2

<!-- source-file: solutions/ch04/examples/descriptors-2/run.js -->
~~~js
const account = { cents: 500 };
Object.defineProperty(account, "formatted", { get() { return "$" + (this.cents / 100).toFixed(2); } });
console.log(account.formatted);
account.cents = 725;
console.log(account.formatted);
~~~

<details><summary>Answer and reasoning</summary>

$5.00, then $7.25. Each access invokes the getter, which reads the current cents through its receiver.
</details>

### Predict the output 3

<!-- source-file: solutions/ch04/examples/descriptors-3/run.js -->
~~~js
const record = { nested: { status: "open" } };
Object.freeze(record);
record.nested.status = "closed";
console.log(record.nested.status);
~~~

<details><summary>Answer and reasoning</summary>

closed. Freeze changes the outer object's own descriptors only. The nested object remains mutable.
</details>

> **Common misconception** Freeze recursively freezes nested objects. It is shallow unless an application writes a deliberate recursive algorithm.

> **Interview Question** How do seal and freeze differ? **Model answer** Both block extensions and make own properties non-configurable. Freeze additionally makes data properties non-writable.

> **Interview Question** Why can a getter surprise a caller? **Model answer** A field-looking read executes code and can be expensive, mutate state, or throw.

### Task: account descriptor

Define a read-only enumerable account ID and computed balance label. Assert flags and output. Hint: defaults differ between assignment and defineProperty. Difficulty: Medium. Reference: [Chapter 04 descriptor task](../../solutions/ch04/tasks/descriptors.md).

## Prototypes, constructors, and classes

An object has an internal prototype link. Lookup checks own properties, then prototypes until null. The legacy accessor named __proto__ can inspect or set this link. Constructor.prototype is a separate property. The new operator uses the constructor's prototype when creating an instance, calls the constructor with the new object as this, then returns an explicit object result if provided. Object.create creates an object with the requested prototype.

Class syntax uses prototypes. Methods are stored on the class prototype. Static members belong to the constructor. Private fields prefixed with # are enforced by JavaScript at runtime. In a derived method, super finds a parent method while preserving the current instance as receiver.

~~~text
instance ──prototype──► Child.prototype ──prototype──► Parent.prototype ──► null
Constructor.prototype is the object linked to instances created by new.
~~~

### Predict the output 1

<!-- source-file: solutions/ch04/examples/prototype-1/run.js -->
~~~js
const base = { currency: "USD" };
const account = Object.create(base);
console.log(account.currency, Object.hasOwn(account, "currency"));
~~~

<details><summary>Answer and reasoning</summary>

USD and false. Lookup follows account's prototype, but account has no own currency property.
</details>

### Predict the output 2

<!-- source-file: solutions/ch04/examples/prototype-2/run.js -->
~~~js
function Account(id) { this.id = id; }
Account.prototype.kind = "wallet";
const account = new Account("ac-7");
account.kind = "vault";
console.log(account.kind, Account.prototype.kind, account instanceof Account);
~~~

<details><summary>Answer and reasoning</summary>

vault, wallet, true. Assignment creates an own property that shadows the prototype property. instanceof finds Account.prototype in the chain.
</details>

### Predict the output 3

<!-- source-file: solutions/ch04/examples/prototype-3/run.js -->
~~~js
class Base { label() { return "base"; } }
class Premium extends Base { label() { return super.label() + ":premium"; } }
const item = new Premium();
console.log(item.label(), Object.getPrototypeOf(item) === Premium.prototype);
~~~

<details><summary>Answer and reasoning</summary>

base:premium and true. super resolves the parent implementation, and the instance directly inherits from Premium.prototype.
</details>

<!-- source-file: solutions/ch04/examples/new-experiment/run.js -->
~~~js
function Account(id) { this.id = id; }
Account.prototype.readId = function () { return this.id; };
const instance = new Account("ac-9");
console.log(Object.getPrototypeOf(instance) === Account.prototype, instance.readId());
~~~

Expected output

~~~text
true ac-9
~~~

> **Common misconception** __proto__ and constructor.prototype are the same property. One exposes an object's prototype link through a legacy accessor. The other is read by new.

> **Interview Question** What does instanceof check by default? **Model answer** It checks whether the constructor's prototype appears in the value's prototype chain.

> **Interview Question** Why can instanceof fail across realms? **Model answer** Each realm may create distinct constructor and prototype objects, so identical conceptual types do not share the same prototype identity.

### Task: trace new

Build an Account constructor and trace its object/prototype links after new. Add an own property that shadows a prototype property. Hint: constructor assignments make own properties. Difficulty: Medium. Reference: [Chapter 04 prototype task](../../solutions/ch04/tasks/new-and-prototypes.md).

## References, copying, and garbage collection

Assigning an object copies its reference. Two variables can point to one object. Spread creates a shallow copy. structuredClone copies supported data graphs, not arbitrary behavior-bearing instances. A tracing collector starts from roots, marks reachable objects, then reclaims unmarked objects. Unreachable cycles can be collected. WeakMap object keys are not kept alive solely by the map. WeakRef observation is nondeterministic and is rarely useful for normal application state.

### Predict the output 1

<!-- source-file: solutions/ch04/examples/memory-1/run.js -->
~~~js
const original = { balance: 10 };
const alias = original;
alias.balance = 20;
console.log(original.balance);
~~~

<details><summary>Answer and reasoning</summary>

20. Assignment copied the reference, so both names reach the same object.
</details>

### Predict the output 2

<!-- source-file: solutions/ch04/examples/memory-2/run.js -->
~~~js
const original = { nested: { active: true } };
const copy = { ...original };
copy.nested.active = false;
console.log(original.nested.active);
~~~

<details><summary>Answer and reasoning</summary>

false. The outer object is copied, but nested remains a shared reference.
</details>

### Predict the output 3

<!-- source-file: solutions/ch04/examples/memory-3/run.js -->
~~~js
const original = { nested: { active: true } };
const copy = structuredClone(original);
copy.nested.active = false;
console.log(original.nested.active, copy.nested.active);
~~~

<details><summary>Answer and reasoning</summary>

true false. The supported nested data graph is cloned, so the nested objects are distinct.
</details>

> **Rule of Thumb** Make ownership and copy depth explicit at API boundaries. A DTO mapping is often clearer than cloning an entity.

> **Interview Question** Can mark-and-sweep collect a cycle? **Model answer** Yes, if the cycle is unreachable from roots. The collector follows reachability, not only reference counts.

> **Interview Question** How can listeners leak memory? **Model answer** A registered callback can retain its lexical environment and every reachable object in it until the listener is removed.

### Task: choose a copy boundary

Select shallow copy, structuredClone, or explicit mapping for a nested account response. Test which nested fields callers may mutate. Difficulty: Hard. Reference: [Chapter 04 memory task](../../solutions/ch04/tasks/copy-boundary.md).

## Chapter project: Inventory hierarchy versus composition

Requirements: model items with integer-cent price and quantity; compare subclass discounts to composed pricing policies; reject invalid quantities; test mutation/copy boundaries. Non-functional goals: deterministic arithmetic, no network, and node:test coverage.

~~~text
ch04-inventory/
├── package.json
├── README.md
├── src/item.js
├── src/policies.js
├── src/cli.js
└── test/inventory.test.js
~~~

- package.json defines ESM, Node engine, and scripts only.
- README.md explains both designs and acceptance output.
- src/item.js exports InventoryItem with validated ID, price, and quantity. It must not depend on HTTP.
- src/policies.js exports fixedDiscount and applyPricingPolicy. It must not mutate the item.
- src/cli.js exports main and prints a deterministic comparison. It must not own domain validation.
- test/inventory.test.js verifies invariants and exact minor-unit totals. It must not use network or timers.

Build steps: implement the item; model a subclass discount; model the same behavior with a policy; test both against one input; compare extension and state ownership. Acceptance: npm test passes and CLI shows equal totals for both designs. Stretch goals: compose tax and discount policies; add a frozen read model; profile before optimizing. Reference: [solutions/ch04/project](../../solutions/ch04/project/README.md).

## Recap

- Descriptors define property access and visibility.
- Lookup checks own properties and follows prototypes.
- new links an instance to constructor.prototype before calling the constructor.
- Classes use prototypes and add runtime private fields.
- Freeze, seal, and preventExtensions are shallow and have distinct effects.
- References alias objects; spread is shallow; structuredClone has supported types.
- Garbage collection can reclaim unreachable cycles.

## Self-check quiz

1. Predict descriptor puzzle 1.
2. What differs between an instance prototype and a constructor prototype property?
3. Why does spread share nested objects?
4. What does freeze change?
5. How can a listener retain an otherwise unused object?

<details><summary>Answers</summary>

1. ac-1 and 0 because the property is non-enumerable by default.
2. The instance link is internal. Constructor.prototype is the object new uses for instance inheritance.
3. Spread copies the nested reference without cloning its target.
4. It blocks extensions and makes own properties non-configurable, and own data properties non-writable.
5. The callback retains lexical bindings that still point to that object.
</details>

## Further reading

- [MDN: Property descriptors](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/defineProperty)
- [MDN: Prototype chain](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Inheritance_and_the_prototype_chain)
- [ECMAScript specification](https://tc39.es/ecma262/) — search OrdinaryCreateFromConstructor and OrdinaryHasInstance.
- [javascript.info: Prototype inheritance](https://javascript.info/prototype-inheritance)
- [Node.js structuredClone](https://nodejs.org/api/globals.html#structuredclonevalue-options)
