package main

import (
	"github.com/silasenrique/pass/internal/handlers"
)

func main() {
	handlers.NewAPI().LoadRotes().Run()
}
