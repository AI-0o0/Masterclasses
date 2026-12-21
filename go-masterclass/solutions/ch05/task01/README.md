# Task 1 reference: Diagnose a nil interface

A nil pointer converted to an interface produces a non-nil interface because its dynamic type is present. Reproduce the two comparisons and explain why the eventual method call may panic. The dedicated interface example in the chapter's typed-nil section uses a *strings.Reader as io.Reader. Avoid reflection-based generic nil detection; define a contract for supported nil receivers instead.
