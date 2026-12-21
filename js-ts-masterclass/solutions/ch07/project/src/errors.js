export class InputReadError extends Error {
  constructor(path, cause) {
    super("Could not read input file", { cause });
    this.name = "InputReadError";
    this.code = "INPUT_READ_FAILED";
    this.path = path;
  }
}

export class OutputWriteError extends Error {
  constructor(path, cause) {
    super("Could not write output file", { cause });
    this.name = "OutputWriteError";
    this.code = "OUTPUT_WRITE_FAILED";
    this.path = path;
  }
}
