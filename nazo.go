package main

import "fmt"

func main() {
	k := byte(37)                                             
	a := "4d515155561f0a0a514044480b4e444b48500b464a0b4f550a" 
	hx := func(c byte) byte {
		if c >= '0' && c <= '9' {
			return c - '0'
		}
		if c >= 'a' && c <= 'f' {
			return c - 'a' + 10
		}
		if c >= 'A' && c <= 'F' {
			return c - 'A' + 10
		}
		return 0
	}
	out := make([]byte, len(a)/2)
	for i := 0; i < len(a); i += 2 {
		v := (hx(a[i]) << 4) | hx(a[i+1])
		out[i/2] = v ^ k
	}
	fmt.Println(string(out))
}
