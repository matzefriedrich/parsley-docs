---
meta:
  title: Parsley CLI - Mocking Made Easy
description: Learn how to use the Parsley CLI to generate mock implementations for service interfaces in Go, configure their behavior, and assert expectations in tests.
icon: file
label: Generate Configurable Mocks
tags: [ examples, code generation ]
order: 80
category:
  - Parsley CLI
  - Advanced Features
---
# Mocking Made Easy with Parsley

In [version v0.9](https://github.com/matzefriedrich/parsley/releases/tag/v0.9.0) of Parsley, a powerful new feature is introduced: the `generate mocks` CLI command. This command generates configurable mock implementations from your service interfaces, making testing faster and more efficient.

In this article, you learn how to use this feature to generate mock objects for interfaces, configure their behavior, and assert expectations for method calls in tests. It also showcases a real-world example of integrating these mocks into your Go test suites.

## Why Mocks?

Mock objects are an essential part of writing unit tests. They allow you to replace the real implementations of your services with objects that simulate their behavior, giving you more control over your test environment. With Parsley's new `generate mocks` command, you can generate mocks that trace method calls, verify parameters, and count invocations without writing additional boilerplate code.

## Defining a Service Interface

Let's begin with a simple service interface, `Greeter`, which defines two methods: `SayHello` and `SayNothing`.

```go
package features

//go:generate parsley-cli generate mocks

type Greeter interface {
    SayHello(name string) (string, error)
    SayNothing()
}
```

By adding the `//go:generate` directive at the top, we instruct Parsley's CLI to generate a mock implementation for this interface.

### The Generated Mock Code

After running the `parsley-cli generate mocks` command, Parsley generates the following mock implementation code. The output file is named after the source file (for `greeter.go`, it is `greeter.mocks.g.go`), and any manual changes will be overwritten if the command is rerun.

```go
package features

import (
    "github.com/matzefriedrich/parsley/pkg/features"
)

type greeterMock struct {
    features.MockBase
    SayHelloFunc   Greeter_SayHelloFunc
    SayNothingFunc Greeter_SayNothingFunc
}

type Greeter_SayHelloFunc func(name string) (string, error)
type Greeter_SayNothingFunc func()

const (
    Function_Greeter_SayHello   = "SayHello"
    Function_Greeter_SayNothing = "SayNothing"
)

func (m *greeterMock) SayHello(name string) (string, error) {
    m.TraceMethodCall(Function_Greeter_SayHello, name)
    return m.SayHelloFunc(name)
}

func (m *greeterMock) SayNothing() {
    m.TraceMethodCall(Function_Greeter_SayNothing)
    m.SayNothingFunc()
}

var _ Greeter = (*greeterMock)(nil)

// NewGreeterMock Creates a new configurable greeterMock object.
func NewGreeterMock() *greeterMock {
    mock := &greeterMock{
        MockBase: features.NewMockBase(),
        SayHelloFunc: func(name string) (string, error) {
            var result0 string
            var result1 error
            return result0, result1
        },
        SayNothingFunc: func() {},
    }
    mock.AddFunction(Function_Greeter_SayHello, "SayHello(name string) (string, error)")
    mock.AddFunction(Function_Greeter_SayNothing, "SayNothing()")
    return mock
}
```

## Selecting Interfaces

By default, a mock is generated for every interface in the source file. Two annotations, placed in a comment line above an interface, change this:

- `//parsley:mock`: generate mocks only for the interfaces marked this way.
- `//parsley:ignore`: generate mocks for all interfaces except the marked ones.

```go
//parsley:mock
type Greeter interface {
    SayHello(name string) (string, error)
    SayNothing()
}

// No mock is generated for this interface, because another one is marked.
type Logger interface {
    Log(message string)
}
```

The annotations are evaluated per source file. If a file contains at least one `//parsley:mock` annotation, `//parsley:ignore` annotations in that file have no effect.

## Configuring Mocks in Tests

Once the mock has been generated, it can be used in your tests as a drop-in replacement for the actual service. You can configure its behavior by overriding the functions for each method in the interface.

Here's an example of how to test the `GreeterMock` type by configuring the behavior of `SayHello` and using Parsley's `Verify` assertion helpers:

```go
package features

import (
    "fmt"
    "github.com/matzefriedrich/parsley/pkg/features"
    "github.com/stretchr/testify/assert"
    "testing"
)

func Test_GreeterMock_SayHello(t *testing.T) {
    // Arrange
    mock := NewGreeterMock()
    mock.SayHelloFunc = func(name string) (string, error) {
        return fmt.Sprintf("Hi, %s", name), nil
    }

    const expectedName = "John"

    // Act
    _, _ = mock.SayHello("Max")
    actual, err := mock.SayHello(expectedName)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "Hi, John", actual)

    assert.True(t, mock.Verify(Function_Greeter_SayHello, features.TimesOnce(), features.Exact(expectedName)))
    assert.True(t, mock.Verify(Function_Greeter_SayHello, features.TimesNever(), features.Exact("Jane")))
    assert.True(t, mock.Verify(Function_Greeter_SayHello, features.TimesExactly(2)))
}
```

## Verifying Method Calls (and Arguments)

The generated mocks automatically trace method calls and allow you to verify how often methods were invoked and with which arguments. Parsley provides a set of powerful assertion helpers to verify method calls:

### Counter Verification Functions

- **TimesOnce**: Verifies that a method was called exactly once.
- **TimesNever**: Verifies that a method was never called.
- **TimesAtLeastOnce**: Verifies that a method was called one or more times.
- **TimesExactly**: Verifies that a method was called exactly `n` times.

### Argument Matching

- **Exact**: Matches arguments exactly.
- **IsAny**: Matches any given argument - use this as a placeholder.

Matchers apply to the arguments by position: the first matcher checks the first argument, the second matcher the second one, and so on. `Verify` counts the calls for which all given matchers succeed. You can omit matchers for trailing arguments, and use `IsAny` to skip an argument that precedes the one you are interested in. For a method `Send(recipient string, urgent bool)`:

```go
mock.Verify(Function_Sender_Send, features.TimesOnce(), features.Exact("John"))                // recipient only
mock.Verify(Function_Sender_Send, features.TimesOnce(), features.IsAny(), features.Exact(true)) // urgent only
```

`Exact` also requires the argument to have the same type as the expected value; for instance, `Exact(1)` does not match an `int64` argument. `Verify` returns `false` if the mock has no function with the given name.

For example, in the test case above:
- The mock verifies that `SayHello` was called **once** with the exact argument `"John"`.

- The mock checks that `SayHello` was **never** called with the argument `"Jane"`.

- Lastly, it verifies that `SayHello` was called **exactly twice** in total.

> **Note:** You can also provide custom `TimesFunc` and `ArgMatch` callbacks to evaluate counter values and method call parameters.


## Conclusion

With the new `generate mocks` command, Parsley makes it easy to create fully configurable and traceable mock objects for your services.

The mock generation feature is especially useful for writing tests, where you want to simulate different service behaviors, verify method calls, and ensure your services interact correctly with each other.

### Using Parsley's Generator Commands Without Runtime Dependency Injection

Parsley's generator commands, like the `generate mocks` command, can be used independently of Parsley's runtime dependency injection. This flexibility allows developers to leverage powerful code generation features, such as creating mock implementations for interfaces, without adopting Parsley's full dependency injection system.

For instance, you may prefer to manually wire your dependencies in a traditional Go setup while still using Parsley’s mock generation capabilities for testing. This makes Parsley a versatile tool that can be integrated into various workflows, whether or not you choose to use runtime dependency injection for your projects.
