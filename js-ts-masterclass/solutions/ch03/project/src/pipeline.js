export function composeMiddleware(middleware, handler) {
  return function run(context) {
    let lastIndex = -1;
    function dispatch(index) {
      if (index <= lastIndex) throw new Error("next called more than once");
      lastIndex = index;
      if (index === middleware.length) return handler(context);
      const current = middleware[index];
      if (!current) throw new Error("Middleware index missing");
      return current(context, () => dispatch(index + 1));
    }
    return dispatch(0);
  };
}
