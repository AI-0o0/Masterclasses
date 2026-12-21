export function validatePlugin(candidate) {
  return (
    candidate !== null &&
    typeof candidate === "object" &&
    typeof candidate.name === "string" &&
    candidate.name.length > 0 &&
    typeof candidate.run === "function"
  );
}
