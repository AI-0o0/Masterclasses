const error = new TypeError("currency must be a string");
console.log(error instanceof Error, error.name, error.message);
