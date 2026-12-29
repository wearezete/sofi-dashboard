package processes

import "context"

type Extraction struct {
	Execute func(ctx context.Context) error
}

func (p *Extraction) RunOnce(ctx context.Context) error {
	return p.Execute(ctx)
}
