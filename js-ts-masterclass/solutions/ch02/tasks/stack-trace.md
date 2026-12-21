# Stack trace task answer

At the helper call the active stack is helper, inner function, outer function, module/global context. Returning from helper pops only the helper frame and resumes the inner function immediately after its call.
