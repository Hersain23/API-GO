package usecase

import (
	"fmt"
	"sync/atomic"
)

var idCounter uint64

func generateID() string {
	newID := atomic.AddUint64(&idCounter, 1)
	return fmt.Sprintf("prod-%d", newID)
}
