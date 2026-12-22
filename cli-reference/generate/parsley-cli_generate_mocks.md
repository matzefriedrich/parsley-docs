## parsley-cli generate mocks

Generate configurable mocks for interface types.

### Synopsis

Generates fully configurable mock implementations for Go interface types. It simplifies the process of creating mocks by analyzing the source code and automatically generating mock structs that adhere to the defined interfaces.

The command is meant to be run through a `//go:generate` directive and writes the mocks to a `<source>.mocks.g.go` file. See [Generate Configurable Mocks](../../advanced-features/generate-mocks.md) for annotations that select interfaces, and for how to verify method calls.

```
parsley-cli generate mocks [flags]
```

### Options

```
  -h, --help   help for mocks
```

### SEE ALSO

* [parsley-cli generate](./index.md)	 - Generate boilerplate code for advanced DI features
