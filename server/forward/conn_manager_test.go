package forward

import (
	"reflect"
	"testing"
)

// sendFile 通知只透传文件元数据：连接层字段不外泄，服务器填充的字段不被发送端覆盖
func TestBuildSendFileNotice(t *testing.T) {
	notice := map[string]string{
		"type":     sendFile,
		"sender":   "dev-1",
		"size":     "10",
		"fileName": "a.txt",
		"fileId":   "5",
		"userId":   "0",
	}
	msg := map[string]string{
		"connType": sendFile, "self": "dev-1", "target": "dev-2", "userId": "0", "key": "secret",
		"platform": "Windows", "appVersion": "1.0.0", "devName": "pc",
		"type": "spoof", "sender": "spoof", "size": "999", "fileName": "spoof.txt", "fileId": "999",
		"md5": "d41d8cd98f00b204e9800998ecf8427e",
	}
	want := map[string]string{
		"type":     sendFile,
		"sender":   "dev-1",
		"size":     "10",
		"fileName": "a.txt",
		"fileId":   "5",
		"userId":   "0",
		"md5":      "d41d8cd98f00b204e9800998ecf8427e",
	}

	got := buildSendFileNotice(notice, msg)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected notice: got %v, want %v", got, want)
	}
	// 原 notice 不被修改
	if _, exists := notice["md5"]; exists {
		t.Fatalf("notice mutated: %v", notice)
	}
}
