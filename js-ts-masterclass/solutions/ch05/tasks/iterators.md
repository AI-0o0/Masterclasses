# Iterator task answer

~~~js
function* pages(items, size) {
  if (!Number.isSafeInteger(size) || size < 1) throw new RangeError("size must be positive");
  for (let offset = 0; offset < items.length; offset += size) {
    yield items.slice(offset, offset + size);
  }
}
~~~
