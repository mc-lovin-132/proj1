package main

import (
	"fmt"
	auth "auth/token"
)

func main(){
	fmt.Println(auth.Add(1,2))
	fmt.Println(auth.Add(1,2))
}