package main

import (
	"fmt"

	authmodule "github.com/kev1nandreas/go-rest-api-template/modules/auth"
)

func main() {
	fmt.Println(authmodule.GenerateRandomKey())
}
