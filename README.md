# False positive when passing optional values to methods

If you have a function argument with a pointer type, protogetter (correctly) allows you to pass an optional field to it:

```go
present(example.HelloWorld) // this works
```

However, the same does not apply to method arguments:

```go
foo{}.present(example.HelloWorld) // this doesn't
```

```
main.go:10:16: avoid direct access to proto field example.HelloWorld, use example.GetHelloWorld() instead (protogetter)
        foo{}.present(example.HelloWorld)
```
