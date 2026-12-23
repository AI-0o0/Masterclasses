async function save() {
  throw new Error("write failed");
}
async function submit(wait) {
  try {
    if (wait) return await save();
    return save();
  } catch (error) {
    return `local: ${error.message}`;
  }
}
console.log(await submit(false).catch((error) => `caller: ${error.message}`));
console.log(await submit(true));
