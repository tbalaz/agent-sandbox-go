package main

import (
	"fmt"
	"os"

	"github.com/tbalaz/agent-sandbox-go/internal/greeting"
)

func main() {
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greeting.Greeting(name))
}
