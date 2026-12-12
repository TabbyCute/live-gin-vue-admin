package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"sort"
	"strings"
	"time"
)

type capability struct {
	Value, Scope string
	Expires      int64
}

func (s *Service) ticket(value, scope string) string {
	payload, _ := json.Marshal(capability{value, scope, time.Now().Add(10 * time.Minute).Unix()})
	sealed := s.tickets.Seal(nil, nil, payload, nil)
	return base64.RawURLEncoding.EncodeToString(sealed)
}
func (s *Service) verifyTicket(ticket, scope string) (string, error) {
	var t capability
	invalid := errors.New("凭据无效或已过期，请刷新后重试")
	b, e := base64.RawURLEncoding.DecodeString(ticket)
	if e != nil || len(b) < s.tickets.Overhead() {
		return "", invalid
	}
	payload, e := s.tickets.Open(nil, nil, b, nil)
	if e != nil || json.Unmarshal(payload, &t) != nil || t.Expires <= time.Now().Unix() || t.Scope != scope || t.Value == "" {
		return "", invalid
	}
	return t.Value, nil
}
func (s *Service) openLog(ticket string) (any, error) {
	u, err := s.verifyTicket(ticket, "log")
	if err != nil {
		return nil, err
	}
	return object{"url": u}, nil
}
func (s *Service) rows(ctx context.Context, op model.Operation, data any) ([]object, any, error) {
	d, ok := data.(object)
	if !ok && data != nil {
		return nil, nil, errors.New("IM 列表响应无效")
	}
	total := d["total"]
	if op.List == "chatLogs" {
		total = d["chatLogsNum"]
	}
	if total == nil {
		total = 0
	}
	rows := []object{}
	ids := []string{}
	items, _ := d[op.List].([]any)
	for _, item := range items {
		row, _ := item.(object)
		if row == nil {
			continue
		}
		for _, key := range []string{"user", "friendUser", "groupInfo", "chatLog"} {
			if nested, ok := row[key].(object); ok {
				for k, v := range nested {
					if _, exists := row[k]; !exists {
						row[k] = v
					}
				}
				delete(row, key)
			}
		}
		for _, k := range []string{"password", "token", "adminToken", "imToken", "chatToken"} {
			delete(row, k)
		}
		if op.ID == "logs" {
			if u := str(row["url"]); u != "" && validURL(u) {
				row["downloadTicket"] = s.ticket(u, "log")
			}
			delete(row, "url")
		}
		if op.List == "chatLogs" {
			if op.ID == "groupMessages" {
				row["conversationID"] = "sg_" + str(row["groupID"])
			} else {
				pair := []string{str(row["sendID"]), str(row["recvID"])}
				sort.Strings(pair)
				prefix := "si_"
				if fmt.Sprint(row["sessionType"]) == "4" {
					prefix = "n_"
				}
				row["conversationID"] = prefix + strings.Join(pair, "_")
			}
		}
		rows = append(rows, row)
		if id := str(row["userID"]); id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 && (op.ID == "accounts" || op.ID == "users") {
		status, e := s.server(ctx, "/user/get_users_online_status", object{"userIDs": ids})
		if e != nil {
			return nil, nil, e
		}
		list, _ := status.([]any)
		byID := map[string]object{}
		for _, item := range list {
			u, _ := item.(object)
			byID[str(u["userID"])] = u
		}
		for _, r := range rows {
			u := byID[str(r["userID"])]
			r["status"] = u["status"]
			var platforms []any
			details, _ := u["detailPlatformStatus"].([]any)
			for _, item := range details {
				p, _ := item.(object)
				platforms = append(platforms, p["platformID"])
			}
			r["platforms"] = platforms
		}
	}
	return rows, total, nil
}
