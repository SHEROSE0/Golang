package main

import "fmt"

func HashCode(dec string) (res string) {
	for _, c := range dec {
		h := (int(c) + len(dec)) % 127
		if h < 32 {
			h += 33
		}
		res += string(rune(h))
	}
	return
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}