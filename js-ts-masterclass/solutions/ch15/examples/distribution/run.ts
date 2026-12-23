type ElementType<T> = T extends readonly (infer Item)[] ? Item : never;
type Distributed = ElementType<readonly ["USD", "EUR"] | readonly [7, 8]>;
const values: Distributed[] = ["USD", "EUR", 7, 8];
console.log(values.join(","));
