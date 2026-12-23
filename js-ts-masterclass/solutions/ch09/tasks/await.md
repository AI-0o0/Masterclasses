# Forgotten-await task

Put a rejecting operation inside try and await it so catch can observe the rejection. A synchronous try block cannot catch an unobserved later rejection. The executable reference is [`answers.js`](answers.js), tested by [`answers.test.js`](answers.test.js) with `node --test solutions/ch09/tasks`.
