package service

import (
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

func (s *Service) Run() error {
	lines, err := s.prod.produce()
	const maxWorkers = 10
	if err != nil {
		return err
	}
	masked := make([]string, 0)
	inputCh := make(chan string, len(lines))
	outputCh := make(chan string, len(lines))
	for _, line := range lines {
		inputCh <- line
	}
	close(inputCh)
	go s.startWork(maxWorkers, inputCh, outputCh)
	for line := range outputCh {
		masked = append(masked, line)
	}
	return s.pres.present(masked)

}

func (s *Service) startWork(maxWorkers int, inputChan <-chan string, outputChan chan<- string) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxWorkers)
	for line := range inputChan {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			res, err := s.cryptHttp(line)
			if err != nil {
				return
			}
			outputChan <- res
		}()
	}
	wg.Wait()
	close(outputChan)

}
