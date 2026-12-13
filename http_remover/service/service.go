package service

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
	if err != nil {
		return err
	}
	masked := make([]string, 0)
	for _, line := range lines {
		line, err = s.cryptHttp(line)
		if err != nil {
			return err
		}
		masked = append(masked, line)
	}
	err = s.pres.present(masked)
	if err != nil {
		return err
	}
	return nil
}
