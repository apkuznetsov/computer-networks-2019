package main

import (
	"fmt"
	"sync"
	"testing"
)

// TestConcurrentStorage нагружает общий storage из нескольких горутин.
// Прогоняется с флагом -race: до появления мьютекса в core.go этот тест
// падал с data race на конкурентных Put/Get/Delete.
func TestConcurrentStorage(t *testing.T) {
	const (
		workers = 8
		ops     = 200
	)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			for j := 0; j < ops; j++ {
				if err := Put(key, "value"); err != nil {
					t.Errorf("Put(%s): %v", key, err)
					return
				}
				if _, err := Get(key); err != nil {
					t.Errorf("Get(%s): %v", key, err)
					return
				}
				if j%10 == 0 {
					if err := Delete(key); err != nil {
						t.Errorf("Delete(%s): %v", key, err)
						return
					}
				}
			}
		}(i)
	}
	wg.Wait()
}
