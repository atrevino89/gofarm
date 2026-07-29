package handler

import (
	"fmt"

	"net/http"
)

func Hello(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintln(w, "You requested %s\n", r.URL.Path)

	fmt.Println("Method:", r.Method)
	fmt.Println("URL:", r.URL)
	fmt.Println("PATH:", r.URL.Path)
	fmt.Println("Host:", r.Host)
	fmt.Println("RemoteAddr:", r.RemoteAddr)
	fmt.Printf("%#v\n", r.URL)

	fmt.Fprintln(w, "hello from go!")
}
