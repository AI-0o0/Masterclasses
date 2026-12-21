# Scope-chain task answer

Start lookup in the current block, then function, then module, then global environment. A function's outer link follows the place where the function was defined. A same-named binding in the caller does not change the callee's lexical chain.
