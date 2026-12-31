package model

import (
	"context"
	"sync"
)

type ContextProcess struct {
	Context     context.Context
	StopContext context.CancelFunc
	WaitGroup   *sync.WaitGroup
}
