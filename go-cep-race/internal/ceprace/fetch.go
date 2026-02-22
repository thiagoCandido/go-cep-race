package ceprace

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type fetchOutcome struct {
	source string
	addr   Address
	err    error
}

func FetchFastest(ctx context.Context, cep string, sources []Source) (Result, error) {
	if len(sources) == 0 {
		return Result{}, errors.New("no sources configured")
	}

	client := DefaultHTTPClient()

	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	ch := make(chan fetchOutcome, len(sources))

	for _, src := range sources {
		src := src
		go func() {
			addr, err := src.Fetch(childCtx, client, src.BaseURL, cep)
			select {
			case ch <- fetchOutcome{source: src.Name, addr: addr, err: err}:
			case <-childCtx.Done():
				return
			}
		}()
	}

	remaining := len(sources)
	var lastErr error

	for remaining > 0 {
		select {
		case out := <-ch:
			remaining--
			if out.err == nil {
				cancel() // discard slower one
				return Result{SourceName: out.source, Address: out.addr}, nil
			}
			lastErr = out.err
		case <-ctx.Done():
			return Result{}, fmt.Errorf("timeout")
		}
	}

	if lastErr == nil {
		lastErr = errors.New("all sources failed")
	}
	return Result{}, fmt.Errorf("all sources failed: %v", lastErr)
}

func newJSONRequest(ctx context.Context, url string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	return req, nil
}
