function reserve() {
  try {
    return "accepted";
  } finally {
    console.log("release lock");
  }
}
console.log(reserve());
