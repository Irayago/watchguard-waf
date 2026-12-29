package main

import (
	"fmt"

	"github.com/irayago/watchguard-waf/config"
	"github.com/irayago/watchguard-waf/src"
)

func main() {
	fmt.Printf("Hello World: %s\n", config.PORT)

	newWaf := src.Waf{}
	newWaf.Run(config.PORT)
}
