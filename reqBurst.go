package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func Burst() {
	for {
		for i := 0; i < 5000; i++ {
			go func() {
				id := uuid.New().String()
				resp, err := http.Get("http://localhost:8080/login?id=" + id)
				fmt.Println("Burst called....")
				if err == nil {
					resp.Body.Close()
				}
			}()

		}
		time.Sleep(100 * time.Millisecond)
	}

}
