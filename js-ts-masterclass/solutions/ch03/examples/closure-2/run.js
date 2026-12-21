function buildReader() {
  let status = "queued";
  const read = () => status;
  status = "posted";
  return read;
}
console.log(buildReader()());
