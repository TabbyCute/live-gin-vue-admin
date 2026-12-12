package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/openimsdk/tools/mcontext"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func decode(r io.Reader, path string) (any, error) {
	var env struct {
		Code   *int   `json:"errCode"`
		Msg    string `json:"errMsg"`
		Detail string `json:"errDlt"`
		Data   any    `json:"data"`
	}
	dec := json.NewDecoder(io.LimitReader(r, 16<<20))
	dec.UseNumber()
	if err := dec.Decode(&env); err != nil || env.Code == nil {
		return nil, errors.New("IM 服务响应格式错误")
	}
	if *env.Code != 0 {
		if path == "/user/add_notification_account" && *env.Code == 1001 && strings.Contains(env.Detail, "userID is used") {
			return nil, errors.New("通知账号 ID 已被占用，请留空自动分配或换一个 ID")
		}
		reason, _, _ := strings.Cut(env.Msg, " |")
		reason, _, _ = strings.Cut(reason, " ->")
		if len([]rune(reason)) > 240 {
			reason = string([]rune(reason)[:240])
		}
		return nil, fmt.Errorf("OpenIM %d · %s", *env.Code, reason)
	}
	return env.Data, nil
}
func (s *Service) call(ctx context.Context, target, path string, data any) (any, error) {
	id := uuid.NewString()
	ctx = mcontext.SetOperationID(ctx, id)
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	base := s.base
	if target == "chat" {
		base = "http://embedded"
	}
	req, err := http.NewRequestWithContext(ctx, "POST", base+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("operationID", id)
	req.Header.Set("Content-Type", "application/json")
	if target == "chat" {
		w := httptest.NewRecorder()
		req.RemoteAddr = "127.0.0.1:0"
		s.runtime.Management.ServeHTTP(w, req)
		return decode(w.Body, path)
	}
	token, err := s.runtime.IM.ImAdminTokenWithDefaultAdmin(ctx)
	if err != nil {
		return nil, errors.New("IM Server 管理鉴权失败")
	}
	req.Header.Set("token", token)
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("IM Server 连接失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IM Server HTTP %d", resp.StatusCode)
	}
	return decode(resp.Body, path)
}
func (s *Service) server(ctx context.Context, path string, v any) (any, error) {
	return s.call(ctx, "im", path, v)
}
