package main

import (
	"log"
	"os"

	starlarkjson "go.starlark.net/lib/json"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func main() {
	raw, err := os.ReadFile("input.json")
	if err != nil {
		log.Fatalf("read input.json: %v", err)
	}

	scriptSrc, err := os.ReadFile("transform.star")
	if err != nil {
		log.Fatalf("read transform.star: %v", err)
	}

	thread := &starlark.Thread{Name: "etl"}

	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "transform.star", scriptSrc, starlark.StringDict{
		"json": starlarkjson.Module,
	})
	if err != nil {
		log.Fatalf("exec starlark: %v", err)
	}

	transformFn, ok := globals["transform"]
	if !ok {
		log.Fatal("transform function not found in script")
	}

	result, err := starlark.Call(thread, transformFn, starlark.Tuple{starlark.String(raw)}, nil)
	if err != nil {
		log.Fatalf("call transform: %v", err)
	}

	output, ok := starlark.AsString(result)
	if !ok {
		log.Fatalf("expected string result, got %s", result.Type())
	}

	if err := os.WriteFile("output.json", []byte(output), 0644); err != nil {
		log.Fatalf("write output.json: %v", err)
	}
}
