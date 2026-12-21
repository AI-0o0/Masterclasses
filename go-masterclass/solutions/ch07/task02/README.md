# Task 2 reference — Module path repair

Set the module path in go.mod to the import prefix used by consumers, then import the package using that exact path plus its directory. Run go mod tidy and go list -m all. An incompatible v2 major release uses a module path ending in /v2 so both v1 and v2 can appear in one build.
