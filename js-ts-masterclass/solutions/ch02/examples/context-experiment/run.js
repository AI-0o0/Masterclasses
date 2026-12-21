function inspectEval() {
  eval("var evalBinding = 1");
  console.log(typeof evalBinding);
}
inspectEval();
