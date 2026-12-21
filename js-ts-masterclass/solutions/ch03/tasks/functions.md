# Function task answer

~~~js
export function normalizeCommand(name, ...flags) {
  if (typeof name !== "string" || name.trim() === "") {
    throw new TypeError("Command name is required");
  }
  return { name: name.toLowerCase(), flags: [...flags] };
}
~~~
