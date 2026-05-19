package main

import (
	"context"
	"fmt"

	"github.com/ollama/ollama/api"
)

func main() {
	c, _ := api.ClientFromEnvironment()
	resp, err := c.List(context.Background())
	fmt.Println(resp, err)
}
