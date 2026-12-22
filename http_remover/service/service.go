package service

import "sync"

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

const maxWorkers = 10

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
	if err != nil {
		return err
	}

	masked := make([]string, 0, len(lines))
	outputCh := make(chan string, len(lines))

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for _, line := range lines {
		sem <- struct{}{}
		wg.Add(1)
		go func(line string) {
			defer wg.Done()
			defer func() { <-sem }()

			line, err := s.cryptHttp(line)
			if err != nil {
				return
			}
			outputCh <- line
		}(line)
	}

	go func() {
		wg.Wait()
		close(outputCh)
	}()

	for line := range outputCh {
		masked = append(masked, line)
	}
	return s.pres.present(masked)
}
