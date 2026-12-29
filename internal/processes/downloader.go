package processes

import "context"

type Downloader struct {
	Execute func(ctx context.Context) error
}

func (p *Downloader) RunOnce(ctx context.Context) error {
	return p.Execute(ctx)
}
