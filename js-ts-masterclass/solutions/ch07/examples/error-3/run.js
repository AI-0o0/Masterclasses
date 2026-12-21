function status() {
  try {
    return "committed";
  } finally {
    return "overridden";
  }
}
console.log(status());
