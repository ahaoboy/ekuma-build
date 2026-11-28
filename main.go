package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/hajimehoshi/ekuma"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("usage: ekuma-run FILE.js [FILE.js ...]")
	}

	ctx := context.Background()
	var vm ekuma.VM
	global := vm.Global()
	toString, err := global.Get(ctx, "String")
	if err != nil {
		log.Fatal(err)
	}

	print := vm.FuncOf("print", func(_ ekuma.Value, args []ekuma.Value) (any, error) {
		parts := make([]string, len(args))
		for i, arg := range args {
			value, err := toString.Invoke(ctx, arg)
			if err != nil {
				return nil, err
			}
			parts[i] = value.String()
		}
		fmt.Println(strings.Join(parts, " "))
		return nil, nil
	})
	if err := global.Set(ctx, "print", print); err != nil {
		log.Fatal(err)
	}
	if err := global.Set(ctx, "console", map[string]any{
		"log": print,
	}); err != nil {
		log.Fatal(err)
	}

	for _, path := range os.Args[1:] {
		source, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		script, err := vm.ParseScript(path, string(source))
		if err != nil {
			log.Fatalf("%s: %v", path, err)
		}
		if _, err := script.Evaluate(ctx); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
	}
}