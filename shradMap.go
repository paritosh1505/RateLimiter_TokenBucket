package main

import (
	"hash"
	"hash/fnv"
	"sync"
)

//array size in go must be const at compile time
// one shrad contain multiple bucket

type Shard struct {
	userDetail map[string]*TokenBucket
	mu         sync.RWMutex
}
type Config struct {
	refillRate float64
	capacity   float64
	shradCount int
}
type ShradStore struct {
	shrads []Shard
	config Config
}

func NewShradStore(cfg Config) *ShradStore {
	s := &ShradStore{
		shrads: make([]Shard, cfg.shradCount),
		config: cfg,
	}
	for i := range s.shrads {
		s.shrads[i] = Shard{
			userDetail: make(map[string]*TokenBucket),
		}
	}
	return s
}

var hval = sync.Pool{
	New: func() any {
		return fnv.New32a()
	},
}

func (s *ShradStore) GetShradKey(keyval string) *Shard {
	hindex := hval.Get().(hash.Hash32)
	hindex.Reset()
	hindex.Write([]byte(keyval))
	index := int(hindex.Sum32()) % (len(s.shrads))
	hval.Put(hindex)
	return &s.shrads[index]
}

func (s *ShradStore) GetBucket(key string) *TokenBucket {
	indexMap := s.GetShradKey(key)
	indexMap.mu.RLock()
	bucket, ok := indexMap.userDetail[key]
	indexMap.mu.RUnlock()
	if ok {
		return bucket
	}
	indexMap.mu.Lock()
	defer indexMap.mu.Unlock()
	bucket, ok = indexMap.userDetail[key]
	if ok {
		return bucket
	}
	bucket = NewTokenBucket(s.config.refillRate, s.config.capacity) //for new user new bucket created
	indexMap.userDetail[key] = bucket

	return bucket
}
