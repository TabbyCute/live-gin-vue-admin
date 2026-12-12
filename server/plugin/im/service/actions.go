package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"github.com/google/uuid"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

type object = map[string]any

func project(v object, names ...string) object {
	out := object{}
	for _, k := range names {
		if x, ok := v[k]; ok {
			out[k] = x
		}
	}
	return out
}
func str(v any) string { s, _ := v.(string); return s }
func validURL(v any) bool {
	if v == nil || str(v) == "" {
		return true
	}
	u, e := url.Parse(str(v))
	return e == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}
func password(s string) string { b := md5.Sum([]byte(s)); return hex.EncodeToString(b[:]) }
func prepare(op model.Operation, v object) (object, error) {
	for k, value := range v {
		switch x := value.(type) {
		case string:
			if len(x) > 16384 {
				return nil, errors.New("字段过长")
			}
		case float64, json.Number, int, bool:
		case []any:
			if len(x) > 500 {
				return nil, errors.New("单次最多 500 项")
			}
			for _, id := range x {
				if str(id) == "" {
					return nil, errors.New("ID 列表格式错误")
				}
			}
		default:
			return nil, fmt.Errorf("字段 %s 格式错误", k)
		}
	}
	for _, k := range []string{"faceURL", "externalUrl", "attachment", "attachmentSnapshot"} {
		if !validURL(v[k]) {
			return nil, errors.New("请输入有效的 HTTP(S) 地址")
		}
	}
	switch op.ID {
	case "createAccount":
		if str(v["nickname"]) == "" || str(v["password"]) == "" || ((str(v["phoneNumber"]) == "" || str(v["areaCode"]) == "") && str(v["email"]) == "") {
			return nil, errors.New("请填写昵称、密码，以及邮箱或带国际区号的手机号")
		}
		v["password"] = password(str(v["password"]))
		return object{"users": []object{v}}, nil
	case "accounts":
		v["normal"] = 1
	case "resetPassword":
		if str(v["newPassword"]) == "" {
			return nil, errors.New("新密码不能为空")
		}
		v["newPassword"] = password(str(v["newPassword"]))
	case "createGroup":
		info := project(v, "groupName", "faceURL", "introduction", "notification", "needVerification", "lookMemberInfo", "applyMemberFriend")
		info["groupType"] = 2
		p := project(v, "ownerUserID", "memberUserIDs", "adminUserIDs")
		p["groupInfo"] = info
		return p, nil
	case "editGroup":
		return object{"groupInfoForSet": v}, nil
	case "setMember":
		if n, ok := v["roleLevel"]; ok && fmt.Sprint(n) != "60" && fmt.Sprint(n) != "20" {
			return nil, errors.New("可设为管理员或普通成员")
		}
		return object{"members": []object{v}}, nil
	case "directMessages":
		if fmt.Sprint(v["sessionType"]) != "4" {
			v["sessionType"] = 1
		}
	case "groupMessages":
		v["sessionType"] = 3
	case "revokeDirect":
		id := str(v["conversationID"])
		if !strings.HasPrefix(id, "si_") && !strings.HasPrefix(id, "n_") {
			return nil, errors.New("用户会话 ID 无效")
		}
	case "revokeGroup":
		if !strings.HasPrefix(str(v["conversationID"]), "sg_") {
			return nil, errors.New("群会话 ID 无效")
		}
	case "addSender":
		v["appMangerLevel"] = 3
	case "senders":
		v["appManagerLevel"] = 3
	}
	if strings.HasSuffix(op.ID, "Upload") {
		size, err := json.Number(fmt.Sprint(v["size"])).Int64()
		if err != nil || size < 1 || size > 64<<20 {
			return nil, errors.New("文件大小须在 1 B 至 64 MiB 之间")
		}
		name := filepath.Base(str(v["name"]))
		if name == "" || name == "." {
			return nil, errors.New("文件名为空")
		}
		v["name"] = "im-admin/" + uuid.NewString() + "/" + name
		v["group"] = "im-admin"
	}
	return v, nil
}
func (s *Service) Execute(ctx context.Context, op model.Operation, req model.Request) (any, error) {
	v := project(req.Values, op.Fields...)
	if len(v) != len(req.Values) {
		return nil, errors.New("请求含未定义字段")
	}
	v, err := prepare(op, v)
	if err != nil {
		return nil, err
	}
	if op.ID == "metrics" {
		return s.metrics(ctx)
	}
	if op.ID == "editSender" {
		if _, err := s.notificationAccount(ctx, str(v["userID"])); err != nil {
			return nil, err
		}
	}
	if strings.HasSuffix(op.ID, "Complete") {
		id, err := s.verifyTicket(str(v["id"]), "upload:"+op.Menu)
		if err != nil {
			return nil, err
		}
		v["id"] = id
	}
	if op.ID == "downloadLog" {
		return s.openLog(str(v["logID"]))
	}
	if op.ID == "publish" || op.ID == "broadcast" {
		return s.publish(ctx, op.ID, v)
	}
	if op.List != "" {
		if req.Page < 1 {
			req.Page = 1
		}
		if req.PageSize == 0 {
			req.PageSize = 20
		}
		if req.PageSize < 1 || req.PageSize > 100 {
			return nil, errors.New("每页条数须为 1 至 100")
		}
		v["pagination"] = object{"pageNumber": req.Page, "showNumber": req.PageSize}
	}
	data, err := s.call(ctx, op.Target, op.Path, v)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(op.ID, "Upload") {
		d, ok := data.(object)
		if !ok || str(d["id"]) == "" {
			return nil, errors.New("无效的上传凭据")
		}
		d["id"] = s.ticket(str(d["id"]), "upload:"+op.Menu)
	}
	if op.List == "" {
		return data, nil
	}
	rows, total, err := s.rows(ctx, op, data)
	if err != nil {
		return nil, err
	}
	return object{"page": req.Page, "pageSize": req.PageSize, "list": rows, "total": total}, nil
}
func (s *Service) metrics(ctx context.Context) (any, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	p := object{"start": start.UnixMilli(), "end": now.UnixMilli(), "pagination": object{"pageNumber": 1, "showNumber": 1}}
	results := object{}
	for _, path := range []string{"user/register", "user/active", "group/create", "group/active"} {
		d, e := s.server(ctx, "/statistics/"+path, p)
		if e != nil {
			return nil, e
		}
		results[path] = d
	}
	if global.GVA_VP != nil && global.GVA_VP.GetString("im.monitor-origin") != "" {
		results["dashboardURL"] = "/api/im/dashboard/d/a506d250-b606-4702-86a7-ac6aa1d069a1/openim?orgId=1&kiosk"
	}
	return results, nil
}
func (s *Service) publish(ctx context.Context, id string, v object) (any, error) {
	sender := str(v["sendID"])
	if sender == "" || str(v["text"]) == "" {
		return nil, errors.New("请选择通知账号并填写正文")
	}
	ids, _ := v["recvIDs"].([]any)
	if id == "broadcast" {
		ids = []any{}
	}
	if id != "broadcast" && len(ids) == 0 {
		return nil, errors.New("请选择收件人")
	}
	account, err := s.notificationAccount(ctx, sender)
	if err != nil {
		return nil, err
	}
	content, err := noticeContent(account, v)
	if err != nil {
		return nil, err
	}
	out, err := s.server(ctx, "/msg/batch_send_msg", object{"isSendAll": id == "broadcast", "sendID": sender, "recvIDs": ids, "senderNickname": account["nickName"], "senderFaceURL": account["faceURL"], "senderPlatformID": 5, "sessionType": 4, "contentType": 1400, "content": content, "offlinePushInfo": object{"title": "系统通知", "desc": v["text"]}})
	if err != nil {
		return nil, err
	}
	d, _ := out.(object)
	if failed, _ := d["failedUserIDs"].([]any); len(failed) > 0 {
		return nil, fmt.Errorf("部分发送失败：%v", failed)
	}
	return out, nil
}
func (s *Service) notificationAccount(ctx context.Context, sender string) (object, error) {
	data, err := s.server(ctx, "/user/search_notification_account", object{"keyword": sender, "appManagerLevel": 3, "pagination": object{"pageNumber": 1, "showNumber": 100}})
	if err != nil {
		return nil, err
	}
	d, _ := data.(object)
	items, _ := d["notificationAccounts"].([]any)
	for _, raw := range items {
		a, _ := raw.(object)
		if a["userID"] == sender {
			return a, nil
		}
	}
	return nil, errors.New("通知账号不存在")
}
