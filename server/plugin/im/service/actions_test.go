package service

import (
	"github.com/flipped-aurora/gin-vue-admin/server/plugin/im/model"
	"strings"
	"testing"
)

func TestCapabilityScopeAndIntegrity(t *testing.T) {
	s := New(nil, "")
	input := "https://storage.invalid/private.log"
	ticket := s.ticket(input, "log")
	if strings.Contains(ticket, input) {
		t.Fatal("ticket disclosed the log URL")
	}
	if _, err := s.verifyTicket(ticket, "upload:imGroups"); err == nil {
		t.Fatal("accepted wrong permission scope")
	}
	if _, err := s.verifyTicket(ticket[1:], "log"); err == nil {
		t.Fatal("accepted damaged ticket")
	}
	if got, err := s.verifyTicket(ticket, "log"); err != nil || got != input {
		t.Fatal("round trip failed")
	}
}

func TestNotificationAccountConflict(t *testing.T) {
	const path = "/user/add_notification_account"
	const conflict = `{"errCode":1001,"errMsg":"ArgsError","errDlt":"userID is used"}`
	for _, test := range []struct{ path, payload, want string }{
		{path, conflict, "通知账号 ID 已被占用，请留空自动分配或换一个 ID"},
		{path, `{"errCode":1001,"errMsg":"ArgsError","errDlt":"app level not supported"}`, "OpenIM 1001 · ArgsError"},
		{"/user/update_notification_account", conflict, "OpenIM 1001 · ArgsError"},
	} {
		if _, err := decode(strings.NewReader(test.payload), test.path); err == nil || err.Error() != test.want {
			t.Errorf("%s: got %v, want %q", test.path, err, test.want)
		}
	}
}
func TestUpstreamJSON(t *testing.T) {
	for _, tt := range []struct {
		id         string
		in         object
		outer, key string
		want       any
	}{
		{"editAccount", object{"userID": "test", "gender": 1}, "", "gender", 1},
		{"editGroup", object{"groupID": "test", "lookMemberInfo": 1}, "groupInfoForSet", "lookMemberInfo", 1},
		{"createGroup", object{"groupName": "test", "needVerification": 2}, "groupInfo", "needVerification", 2},
	} {
		got, e := prepare(model.Operation{ID: tt.id}, tt.in)
		if e != nil {
			t.Fatal(e)
		}
		if tt.outer != "" {
			got = got[tt.outer].(object)
		}
		if got[tt.key] != tt.want {
			t.Errorf("%s field %s", tt.id, tt.key)
		}
	}
}
func TestNotificationMedia(t *testing.T) {
	content, err := noticeContent(object{"nickName": "notice"}, object{"attachment": "https://storage.invalid/a.png", "attachmentType": "image", "attachmentMime": "image/png", "attachmentWidth": 16, "attachmentHeight": 16})
	if err != nil || content["mixType"] != 1 || content["pictureElem"] == nil {
		t.Fatal("image notification")
	}
	_, err = noticeContent(object{}, object{"attachment": "https://storage.invalid/a.mp4", "attachmentType": "video"})
	if err == nil {
		t.Fatal("accepted video without its cover")
	}
}
