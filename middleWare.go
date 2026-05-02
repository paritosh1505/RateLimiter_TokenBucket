package main

import (
	"fmt"
	"net/http"
	"time"

	_ "net/http/pprof"
)

const shradSize = 42

func RateLimiter(storage *ShradStore) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("***********", r.RemoteAddr)
			getip := r.RemoteAddr
			bucket := storage.GetBucket(getip)
			status, _ := bucket.Allow(time.Now())
			if !status {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("Too many request"))
				return
			}
			next.ServeHTTP(w, r)

		})
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Login successfull"))
}
