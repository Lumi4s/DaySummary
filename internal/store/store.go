package store

import "sync"

type Store struct {
	mu  sync.Mutex
	Dir string
}
