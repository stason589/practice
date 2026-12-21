package service

import (
	"context"
	"errors"
	"sync"
)

type Producer interface {
	produce() ([]string, error)
}

type Presenter interface {
	present([]string) error
}

type Service struct {
	prod Producer
	pres Presenter
}

type task struct {
	index int
	text  string
}

type result struct {
	index int
	text  string
	err   error
}

func NewService(prod Producer, pres Presenter) *Service {
	return &Service{prod: prod, pres: pres}
}

func (s Service) cryptHttp(msg string) (string, error) {
	prefix := []byte("http://")
	byteMsg := []byte(msg)
	for i := 0; i < len(byteMsg); i++ {
		if byteMsg[i] == prefix[0] {
			matched := true
			for j, k := 0, i; j < len(prefix); j, k = j+1, k+1 {
				if k >= len(byteMsg) {
					matched = false
					break
				}
				if prefix[j] != byteMsg[k] {
					matched = false
					break
				}
			}
			if matched {
				for j := i + len(prefix); j < len(byteMsg) && byteMsg[j] != ' '; j++ {
					byteMsg[j] = '*'
				}
			}
		}
	}
	result := string(byteMsg)
	return result, nil
}

func (s *Service) Run(ctx context.Context) error {
	lines, err := s.prod.produce()
	const maxWorkers = 10

	if err != nil {
		return err
	}

	sem := make(chan struct{}, maxWorkers)
	inputCh := make(chan task, len(lines))
	outputCh := make(chan result, len(lines))
	var wg sync.WaitGroup
	masked := make([]string, len(lines))
	go func() {
		for i, line := range lines {
			inputCh <- task{index: i, text: line}
		}
		close(inputCh)
	}()
loop:
	for i := range inputCh {
		select {
		case sem <- struct{}{}:
			wg.Add(1)
			go func(i task) {
				defer wg.Done()
				defer func() { <-sem }()
				res, localErr := s.cryptHttp(i.text)
				outputCh <- result{index: i.index, text: res, err: localErr}

			}(i)
		case <-ctx.Done():
			break loop
		}
	}
	go func() {
		wg.Wait()
		close(outputCh)
	}()
	var errs []error
	for i := range outputCh {
		if i.err != nil {
			errs = append(errs, i.err)
		}
		masked[i.index] = i.text

	}

	if ctx.Err() != nil {
		errs = append(errs, ctx.Err())
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return s.pres.present(masked)
}
