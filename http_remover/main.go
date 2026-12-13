package main

import (
	"fmt"
)

func CryptHttp(msg string) (string, error) {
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

func main() {
	message := "Hello, it's my page: http://localhost.com http://localhost.com http://234 http://localhost.com"
	result, err := CryptHttp(message)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)
}
