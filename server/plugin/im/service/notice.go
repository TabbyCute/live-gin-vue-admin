package service

import (
	"errors"
	"strings"
)

func noticeContent(account, v object) (object, error) {
	c := object{"notificationName": account["nickName"], "notificationFaceURL": account["faceURL"], "notificationType": 1, "text": v["text"], "url": v["externalUrl"], "externalUrl": v["externalUrl"], "mixType": 0}
	url := str(v["attachment"])
	if url == "" {
		return c, nil
	}
	switch v["attachmentType"] {
	case "image":
		img := object{"type": v["attachmentMime"], "size": v["attachmentSize"], "width": v["attachmentWidth"], "height": v["attachmentHeight"], "url": url}
		c["pictureElem"] = object{"sourcePicture": img, "bigPicture": img, "snapshotPicture": img}
		c["mixType"] = 1
	case "video":
		if str(v["attachmentSnapshot"]) == "" {
			return nil, errors.New("需要上传视频封面")
		}
		c["videoElem"] = object{"videoUrl": url, "videoType": v["attachmentMime"], "videoSize": v["attachmentSize"], "duration": v["attachmentDuration"], "snapshotUrl": v["attachmentSnapshot"], "snapshotSize": v["attachmentSnapshotSize"], "snapshotWidth": v["attachmentWidth"], "snapshotHeight": v["attachmentHeight"]}
		c["mixType"] = 2
	default:
		return nil, errors.New("请使用文件选择器上传通知图片或视频")
	}
	if !strings.HasPrefix(str(v["attachmentMime"]), str(v["attachmentType"])+"/") {
		return nil, errors.New("附件媒体类型不一致")
	}
	return c, nil
}
