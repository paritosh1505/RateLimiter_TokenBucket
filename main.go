package main

import (
	"net/http"
)

func main() {
	cfgVal := Config{
		refillRate: 10,
		capacity:   12,
		shradCount: 5,
	}
	cfgEntry := NewShradStore(cfgVal)
	mux := http.NewServeMux()
	//create shrad store
	mux.Handle("/login", RateLimiter(cfgEntry)(http.HandlerFunc(loginHandler)))
	go Burst()

	http.ListenAndServe(":8080", mux)

}
