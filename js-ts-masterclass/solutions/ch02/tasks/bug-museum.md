# Bug museum answer

- The var loop creates one binding at function/module scope, so each callback returns the final loop value 3.
- A let binding is created for each iteration and each callback keeps that iteration's binding.
- A lexical binding exists before initialization but is in its TDZ. Access, including typeof, throws ReferenceError.
- A function declaration is initialized during declaration instantiation. A var function expression binding starts as undefined and receives its function value at the assignment statement.
- A class declaration is lexical and remains unavailable in its TDZ until its declaration executes.
