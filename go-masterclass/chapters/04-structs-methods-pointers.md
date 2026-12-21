# Chapter 04 — Structs, Methods and Pointers

## Title and overview

Structs let a Go program name and group related data. Methods let that data expose useful behavior, while pointers let a method update an existing value or avoid copying a large value. This chapter focuses on modeling invariants clearly, choosing receiver types deliberately, and understanding what a pointer does and does not guarantee. The Inventory Manager project applies these ideas to product stock.

## Learning objectives

After this chapter you can:

- Define structs that group fields around a domain concept.
- Use struct tags for metadata consumed by packages such as encoding/json.
- Choose value or pointer receivers based on mutation, size, and consistency.
- Use zero values intentionally and write constructors only when invariants require them.
- Explain nil pointers, address-taking, dereferencing, and pointer copying.
- Prevent callers from mutating internal state through returned pointers or shared slices.
- Implement a small inventory model with validation and stock invariants.

## Concepts

### 1. Structs, tags, and domain-shaped data

A struct is a value containing named fields. Struct literals can use field names, which is safer when a type has several fields or may change. A struct tag is metadata attached to a field; the language stores it as part of the type, and packages such as encoding/json interpret their own tag keys. Tags do not validate data and are not behavior by themselves.

~~~go
package main

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	SKU       string `json:"sku"` 
	Name      string `json:"name"` 
	UnitCents int64  `json:"unit_cents"` 
	InStock   int    `json:"in_stock"` 
}

func main() {
	product := Product{SKU: "MUG-7", Name: "travel mug", UnitCents: 1599, InStock: 12}
	data, err := json.Marshal(product)
	if err != nil {
		fmt.Println("encode product:", err)
		return
	}
	fmt.Println(string(data))
}
~~~

Expected output:

~~~text
{"sku":"MUG-7","name":"travel mug","unit_cents":1599,"in_stock":12}
~~~

Field names in the struct remain Go identifiers; JSON tags define wire names. A zero-valued Product is valid Go but may not be a valid inventory record. Validation belongs in an explicit method or constructor, not in the tag.

> **Non-idiomatic:** Rely on field order in Product{"MUG-7", "travel mug", 1599, 12} in application code.
>
> **Idiomatic:** Use named fields so readers can see which value fills each field.

> **Why Go does it this way:** Structs are plain values with predictable layout and composition. Tags provide opt-in metadata without a runtime reflection requirement in every type.

> **Common mistakes:** Treating tags as validation; assuming JSON field names match Go fields by default; exporting fields without deciding whether callers should modify them.

> **Idiomatic way:** Keep fields public when external packages need direct data access or serialization. Otherwise keep them private and expose operations that preserve invariants.

#### Mid-chapter task 1 — Validate a stock item

**Description:** Define a StockItem struct and validate its fields.

**Requirements:** SKU and name must be non-empty after trimming; unit price must be positive integer cents; quantity must be nonnegative. Implement Validate() error. Validation must not mutate fields.

**Example input/output:** SKU “PEN-3”, name “blue pen”, 125 cents, quantity 20 is valid. A zero-cent price returns an error.

**Hint:** Keep money as int64 minor units and check each invariant separately so the error identifies the bad field.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch04/task01/README.md).

### 2. Value and pointer receivers

A method is a function associated with a receiver type. A value receiver gets a copy of the receiver. It suits small values and methods that observe state without mutation. A pointer receiver gets the address and can update the original value. Pointer receivers also avoid copying larger structs. If some methods need pointer receivers because they mutate state, using pointer receivers consistently for the rest of that type often avoids confusing method-set differences.

~~~go
package main

import "fmt"

type Stock struct {
	SKU      string
	Quantity int
}

func (stock Stock) Label() string {
	return fmt.Sprintf("%s: %d available", stock.SKU, stock.Quantity)
}

func (stock *Stock) Adjust(delta int) error {
	if stock == nil {
		return fmt.Errorf("stock is nil")
	}
	if stock.Quantity+delta < 0 {
		return fmt.Errorf("adjustment would make stock negative")
	}
	stock.Quantity += delta
	return nil
}

func main() {
	stock := Stock{SKU: "BOX-9", Quantity: 4}
	fmt.Println(stock.Label())
	if err := stock.Adjust(3); err != nil {
		fmt.Println("adjust:", err)
		return
	}
	fmt.Println(stock.Label())
}
~~~

Expected output:

~~~text
BOX-9: 4 available
BOX-9: 7 available
~~~

Go automatically takes the address of an addressable value for a pointer-receiver method call such as stock.Adjust(3). That convenience does not change the method's declared receiver or make a non-addressable temporary mutable. A nil pointer receiver can be called; the method must check nil before dereferencing if nil is supported.

> **Common mistakes:** Using a value receiver and expecting mutation to reach the caller; mixing receiver styles with no reason; calling through a nil pointer without a guard; making every receiver a pointer “just in case.”

> **Idiomatic way:** Use a pointer receiver when the method mutates, the value is large, or consistency for the type calls for it. Use a value receiver for small immutable values when copying is safe.

#### Mid-chapter task 2 — Optional restock limit

**Description:** Add an optional maximum quantity without making zero-value StockItem invalid by default.

**Requirements:** Represent an absent maximum separately from a maximum of zero. Implement a method that checks whether a restock amount would exceed a configured maximum. Negative restock requests are invalid. Do not change the current stock during a failed check.

**Example input/output:** Stock 8 with maximum 10 accepts restock 2 and rejects restock 3. No maximum means no cap.

**Hint:** A pointer to int can express absent versus present, but document ownership and avoid exposing a mutable pointer that callers can change behind the type's back. A boolean plus integer is another clear option.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch04/task02/README.md).

### 3. Zero values and constructors

Every type has a zero value. A zero value is useful when it already represents a safe empty state: a zero-valued bytes.Buffer can be written to, and a zero-valued sync.Mutex can be locked. Your own types should also consider whether their zero values are ready for use. If a struct's zero value violates an invariant, make construction explicit and prevent callers from creating invalid values directly when practical.

A constructor in Go is an ordinary function, conventionally named NewType. It is not required by the language and does not need to exist for every struct. Constructors are useful for validation, initializing maps, hiding fields, or applying defaults. A constructor may return an error if input can be invalid.

~~~go
package main

import (
	"errors"
	"fmt"
	"strings"
)

type Catalog struct {
	items map[string]string
}

func NewCatalog() *Catalog {
	return &Catalog{items: make(map[string]string)}
}

func (catalog *Catalog) Add(sku, name string) error {
	if catalog == nil {
		return errors.New("catalog is nil")
	}
	sku = strings.TrimSpace(sku)
	name = strings.TrimSpace(name)
	if sku == "" || name == "" {
		return errors.New("sku and name are required")
	}
	if catalog.items == nil {
		catalog.items = make(map[string]string)
	}
	catalog.items[sku] = name
	return nil
}

func main() {
	var catalog Catalog
	if err := catalog.Add("MUG-7", "travel mug"); err != nil {
		fmt.Println("add:", err)
		return
	}
	fmt.Println(catalog.items["MUG-7"])
}
~~~

Expected output:

~~~text
travel mug
~~~

The constructor prepares a map, and Add also lazily initializes it, so the zero value is usable. This can be a deliberate convenience. If initialization had complex invariants, private fields plus a constructor could be the better contract. The method also handles a nil receiver explicitly; many types instead document that nil receivers are invalid.

> **Go Proverb:** Make the zero value useful.

> **Common mistakes:** Adding a constructor that only repeats a struct literal; leaving nil internal maps unusable with no documentation; assuming a constructor is the only way callers can create exported-field structs.

> **Idiomatic way:** Prefer a useful zero value where it stays clear. Use NewType when setup or validation is meaningful, and keep internal state private when invariants matter.

### 4. Pointers, copying, and ownership

A pointer stores the address of a value. The zero value of a pointer is nil. The address operator & obtains an address for an addressable value, and * dereferences a pointer. Copying a pointer copies the address, so both pointers refer to the same object. A pointer is not an ownership system: Go does not track a unique owner or automatically make pointed-to state safe for concurrent use.

Use pointers when a method must mutate a value, when copying is expensive, or when nil has meaningful optional-state semantics. Use values for small data with clear independent-copy behavior. Do not return pointers to internal mutable data unless callers are meant to share it. A returned copy is often safer for simple structs.

~~~go
package main

import "fmt"

type Account struct {
	Owner string
	Cents int64
}

func changeOwner(account *Account, owner string) {
	account.Owner = owner
}

func main() {
	original := Account{Owner: "Mina", Cents: 5000}
	copyOfValue := original
	sharedAddress := &original
	changeOwner(sharedAddress, "Nadia")
	fmt.Println("original:", original.Owner)
	fmt.Println("value copy:", copyOfValue.Owner)
	fmt.Println("pointer sees:", sharedAddress.Owner)
	var absent *Account
	fmt.Println("optional account is nil:", absent == nil)
}
~~~

Expected output:

~~~text
original: Nadia
value copy: Mina
pointer sees: Nadia
optional account is nil: true
~~~

The value copy remains independent because these fields are strings and integers. If a struct contains a slice, map, or pointer, copying the struct copies that field's descriptor or address; the referenced storage may still be shared. Decide ownership field by field.

> **Common mistakes:** Thinking a pointer automatically makes a struct safe to share; returning internal pointers that let callers bypass validation; assuming a value copy deep-copies maps or slices; dereferencing nil.

> **Idiomatic way:** Make mutation explicit in method signatures and document shared state. Return values when a snapshot is intended. Use nil only when absence is a real domain state.

### 5. Receiver method sets and API consistency

A type's method set determines which methods it implements and which calls are valid through a value or pointer. A value type's method set includes methods declared with value receivers. A pointer type's method set includes both value- and pointer-receiver methods. For addressable variables, Go permits convenient calls by taking an address, but that convenience does not mean the value type's method set contains pointer-receiver methods. Interfaces make this distinction especially visible; Chapter 05 will practice it directly.

~~~go
package main

import "fmt"

type Dimensions struct {
	Width  int
	Height int
}

func (d Dimensions) Area() int {
	return d.Width * d.Height
}

func (d *Dimensions) Resize(width, height int) {
	d.Width = width
	d.Height = height
}

func main() {
	dimensions := Dimensions{Width: 4, Height: 3}
	dimensions.Resize(5, 2)
	fmt.Println("area:", dimensions.Area())
	fmt.Println("dimensions:", dimensions)
}
~~~

Expected output:

~~~text
area: 10
dimensions: {5 2}
~~~

Calling Resize on an addressable Dimensions variable is shorthand for calling it on its address. When designing a public type, choose receiver style consistently so callers do not have to guess whether a method mutates or copies.

> **Tip:** A receiver is a parameter with a type-specific name. Choose a short, consistent name such as item or catalog; avoid generic names like this.

## Chapter project — Inventory Manager

### Overview and learning goals

Build an interactive in-memory stock manager for a small warehouse. A product has identity and price; stock adjustments must preserve the invariant that quantity never becomes negative. The project applies struct tags, value and pointer receivers, constructors, validation, maps, and method-set consistency.

### Functional requirements

1. Support commands add SKU NAME UNIT_CENTS QUANTITY, show SKU, adjust SKU DELTA, list, and quit.
2. SKU and product name must be non-empty; unit price must be positive integer cents; initial stock cannot be negative.
3. Adding an existing SKU returns an error and leaves the existing product unchanged.
4. Adjustments may be positive or negative but must not make stock negative. A successful adjustment updates exactly one product.
5. Show reports SKU, name, unit cents, and quantity. List sorts products by SKU.
6. Invalid commands print a clear error and keep the interactive program running.
7. EOF exits cleanly. Commands are whitespace separated; product names are a single token in this first version.
8. Keep product fields private where necessary so callers cannot bypass validation; expose a read-only snapshot for display.

### Non-functional requirements

- Use only the standard library and integer cents for price.
- Keep model behavior in package inventory and terminal input/output in main.
- Test invalid construction, duplicate SKU, stock adjustment boundaries, and sorted listing.
- The zero-value Catalog must be safe to use, or document and enforce constructor-only use.

### File structure

~~~text
ch04-inventory/
├── go.mod
├── README.md
├── main.go
├── main_test.go
└── inventory/
    ├── item.go
    ├── catalog.go
    └── inventory_test.go
~~~

### File-by-file description

- go.mod: module name and go 1.23; no third-party dependencies.
- README.md: command syntax, example session, invariants, and test commands; no duplicated source listings.
- main.go: scanner loop, command parsing, rendering, and exit behavior; no stock mutation rules.
- main_test.go: command loop tests with injected readers/writers; no os.Exit calls.
- inventory/item.go: Item model, immutable Snapshot, NewItem validation, and value-receiver display/line-value methods; no map storage or terminal I/O.
- inventory/catalog.go: Catalog zero-value initialization, add/get/adjust/list operations; no command parsing or printing.
- inventory/inventory_test.go: table-driven domain tests for item and catalog behavior; no real stdin/stdout.

### Step-by-step build guide

1. Define Item with private fields and a Snapshot struct with exported display fields. Add NewItem returning (Item, error).
2. Add a value-receiver Snapshot method and a value-receiver LineValueCents method. Explain why an Item copy is safe because its fields are scalar/string values.
3. Define Catalog with a private map keyed by SKU. Make its zero value usable by initializing the map in Add.
4. Add Add, Get, Adjust, and List methods. Return snapshots, not pointers to map-held items.
5. In Adjust, validate existence and calculate the prospective quantity before assigning it. Reject negative resulting stock.
6. Sort List results by SKU with slices.SortFunc or sort.Slice.
7. Implement a run function accepting io.Reader, io.Writer, and io.Writer for injectable command tests.
8. Parse one command per input line with strings.Fields. Keep errors local to a command so the next line can still run.
9. Add tests for the stock invariant and duplicate behavior. Pipe a scripted session to the CLI and compare exact output.

### Acceptance criteria

- go test ./... and go vet ./... pass; gofmt is clean.
- Add MUG-7 mug 1599 4 succeeds; a duplicate SKU is rejected without changing the original.
- Adjust MUG-7 -4 leaves zero stock; Adjust MUG-7 -1 then fails and stock remains zero.
- List always sorts by SKU, independent of map iteration order.
- An invalid command prints an error and the following valid command still executes.
- EOF exits without panic and does not print an extra error.

### Stretch goals

- Allow quoted names with spaces using encoding/csv or a documented command grammar.
- Add an optional maximum stock value, representing absence explicitly.
- Add JSON export of sorted snapshots using the struct tags introduced in this chapter.

**Reference solution:** [Inventory Manager](../solutions/ch04/project/README.md).

## Recap

- Structs group data into domain-shaped values; named struct literals are easier to review.
- Struct tags are metadata interpreted by packages and do not enforce invariants.
- Value receivers work on copies; pointer receivers can mutate the original.
- Go may take the address for a method call on an addressable value, but method sets remain distinct.
- Useful zero values reduce setup; constructors are appropriate when validation or initialization matters.
- Nil pointers represent no value and must be checked before dereferencing when supported.
- Copying a struct with reference-like fields can still share underlying data.
- Pointers do not provide exclusive ownership or concurrency safety.
- Return snapshots when callers need a safe view of internal state.
- Make stock changes through one method that checks the invariant before mutation.

## Self-check quiz

1. What does a struct tag do, and what does it not do?
2. When is a pointer receiver appropriate?
3. Why might a constructor be useful even though Go has no constructor syntax?
4. What can remain shared when a struct containing a slice is copied by value?
5. Why should Catalog.List sort its results before display?

<details>
<summary>Answers</summary>

1. It attaches metadata interpreted by packages such as encoding/json; it does not validate or enforce the field.
2. When a method mutates the receiver, copying is costly, or consistency with the type's other methods calls for pointers.
3. It can validate inputs, initialize internal state, apply defaults, or keep fields private.
4. The slice descriptor is copied, but both slices may reference the same backing array.
5. Map iteration order is unspecified, so sorting makes output stable.

</details>

## Further reading

- [A Tour of Go: Structs, pointers, and methods](https://go.dev/tour/moretypes/2)
- [Go specification: Struct types and method sets](https://go.dev/ref/spec#Struct_types)
- [Effective Go: Methods](https://go.dev/doc/effective_go#methods)
- [Go Blog: Methods and interfaces](https://go.dev/blog/methods)
- [Go Proverbs](https://go-proverbs.github.io/)
- [encoding/json](https://pkg.go.dev/encoding/json), [reflect](https://pkg.go.dev/reflect), [slices](https://pkg.go.dev/slices)

