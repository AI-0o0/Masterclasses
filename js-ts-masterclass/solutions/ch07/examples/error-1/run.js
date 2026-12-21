try {
  throw new RangeError("amount outside limit");
} catch (error) {
  console.log(error.name);
}
