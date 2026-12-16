package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func hello(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.URL.Query().Get("name")) }
func main() {
	w := httptest.NewRecorder()
	hello(w, httptest.NewRequest("GET", "/?name=Ada", nil))
	fmt.Println(w.Code, w.Body.String())
}
