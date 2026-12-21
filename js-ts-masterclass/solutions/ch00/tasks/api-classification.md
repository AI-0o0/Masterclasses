# API classification reference

| API | Classification | Reason |
|---|---|---|
| Promise | ECMAScript | Promise behavior is part of the language specification. |
| Array | ECMAScript | Arrays are built-in language objects. |
| process | Node host | It describes and controls the Node process. |
| setTimeout | Host-provided | Browsers and Node provide timers, with host-specific scheduling details. |
| document | Browser host | It represents the browser document. |
| Buffer | Node host | It is Node's byte-sequence API. |
