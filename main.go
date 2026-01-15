package main

import examplev1 "github.com/haines/protogetter-false-positive/gen/example/v1"

func main() {
	example := &examplev1.Example{}
	present(example.HelloWorld)       // this works
	foo{}.present(example.HelloWorld) // this doesn't
}

func present(optional *string) bool {
	return optional != nil
}

type foo struct{}

func (foo) present(optional *string) bool {
	return optional != nil
}
