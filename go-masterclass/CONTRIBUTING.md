# Contributing

Thanks for improving the Go Masterclass.

## Quality gate

Before opening a pull request, run the full check suite from the course root:

```bash
make check
```

Format, build, vet, test, and race checks must pass. New code examples need
tests, and chapter text must match the code it describes.

## Style

- Keep chapters in the existing structure: objectives, concepts, examples,
  tasks, recap, and self-check questions.
- Prefer the simplest working version first, then refine it.
- Do not commit compiled binaries or generated output; see `.gitignore`.
