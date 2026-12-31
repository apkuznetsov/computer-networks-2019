package main

import (
	"errors"
	"sync"
)

var (
	storage   = make(map[string]string)
	storageMu sync.Mutex
)

var ErrorNoSuchKey = errors.New("no such key")

func Put(key string, val string) error {
	storageMu.Lock()
	defer storageMu.Unlock()
	storage[key] = val
	return nil
}

func Get(key string) (string, error) {
	storageMu.Lock()
	defer storageMu.Unlock()
	val, ok := storage[key]
	if !ok {
		return "", ErrorNoSuchKey
	}

	return val, nil
}

func Delete(key string) error {
	storageMu.Lock()
	defer storageMu.Unlock()
	delete(storage, key)
	return nil
}
