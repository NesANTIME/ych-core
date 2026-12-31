package util

import "context"

type Panic struct {
	Context    context.Context
	ChannelErr chan error
}

func NewPanic(ctx context.Context, chErr chan error) *Panic {
	return &Panic{
		Context:    ctx,
		ChannelErr: chErr,
	}
}

func (p *Panic) Return(err error) {
	select {
	case p.ChannelErr <- err:
	case <-p.Context.Done():
		return
	}
}
