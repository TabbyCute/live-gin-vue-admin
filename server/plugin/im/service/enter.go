package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"github.com/openimsdk/chat/gvaembed"
	"net/http"
	"time"
)

type Service struct {
	runtime *gvaembed.Runtime
	base    string
	http    *http.Client
	tickets cipher.AEAD
}

var ServiceGroupApp *Service

func New(runtime *gvaembed.Runtime, base string) *Service {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	tickets, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return &Service{runtime: runtime, base: base, tickets: tickets, http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (s *Service) Check(ctx context.Context) error {
	_, err := s.server(ctx, "/user/get_users", map[string]any{"pagination": map[string]int{"pageNumber": 1, "showNumber": 1}})
	return err
}
