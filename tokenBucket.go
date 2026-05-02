package main

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type TokenBucket struct {
	mu         sync.Mutex
	refillRate float64
	token      float64
	lastRefill time.Time
	capacity   float64
}

func NewTokenBucket(refillRate float64, capacity float64) *TokenBucket {
	if capacity <= 0 {
		panic("invalid capacity")
	}
	if refillRate <= 0 {
		panic("invalid refill rate")
	}
	return &TokenBucket{
		refillRate: refillRate,
		token:      capacity,
		lastRefill: time.Now(),
		capacity:   capacity,
	}
}
func (t *TokenBucket) Allow(current_time time.Time) (bool, time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	//next two line are called as bukcet refill
	elapse_time := current_time.Sub(t.lastRefill).Seconds()
	if elapse_time < 0 {
		elapse_time = 0
	}
	tokencount := min(t.capacity, t.token+(t.refillRate)*float64(elapse_time))

	t.lastRefill = current_time
	if tokencount >= 1 {
		//since we are following common approach not weighted token hence decrease token by 1--1 req=1 token
		t.token = tokencount - 1
		return true, 0
	} else {
		t.token = tokencount
		missing_token := 1 - tokencount
		waitTime := missing_token / t.refillRate
		waitDuration := time.Duration(waitTime * float64(time.Second))
		return false, waitDuration
	}

}

func GetIp(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
