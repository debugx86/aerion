package imap

import (
	"testing"

	"github.com/emersion/go-imap/v2"
)

// TestDetermineFolderTypeChineseNames covers NetEase/Sina/QQ style folder
// names when a server omits RFC 6154 SPECIAL-USE attributes.
func TestDetermineFolderTypeChineseNames(t *testing.T) {
	cases := []struct {
		name  string
		attrs []imap.MailboxAttr
		want  FolderType
	}{
		{"已发送", nil, FolderTypeSent},
		{"草稿箱", nil, FolderTypeDrafts},
		{"草稿", nil, FolderTypeDrafts},
		{"已删除", nil, FolderTypeTrash},
		{"废纸篓", nil, FolderTypeTrash},
		{"回收站", nil, FolderTypeTrash},
		{"垃圾邮件", nil, FolderTypeSpam},
		{"垃圾箱", nil, FolderTypeSpam},
		{"归档", nil, FolderTypeArchive},
		{"Sent Messages", nil, FolderTypeSent},
		{"Deleted Messages", nil, FolderTypeTrash},
		{"Drafts", nil, FolderTypeDrafts},
		{"Junk", nil, FolderTypeSpam},
		{"INBOX", nil, FolderTypeInbox},
		{"其他文件夹", nil, FolderTypeFolder},
		// SPECIAL-USE attribute wins over the name
		{"Sent", []imap.MailboxAttr{imap.MailboxAttrSent}, FolderTypeSent},
		{"草稿箱", []imap.MailboxAttr{imap.MailboxAttrDrafts}, FolderTypeDrafts},
	}
	for _, tc := range cases {
		if got := determineFolderType(tc.name, tc.attrs); got != tc.want {
			t.Errorf("determineFolderType(%q, %v) = %v, want %v", tc.name, tc.attrs, got, tc.want)
		}
	}
}

// TestMarkIDRequiredFiresCallbackOnce verifies the pool is notified exactly
// once when the client learns the server requires an IMAP ID command.
func TestMarkIDRequiredFiresCallbackOnce(t *testing.T) {
	c := NewClient(ClientConfig{})
	calls := 0
	c.SetOnIDRequired(func() { calls++ })
	if c.IDRequired() {
		t.Fatal("IDRequired must start false")
	}
	c.markIDRequired()
	c.markIDRequired()
	if !c.IDRequired() {
		t.Fatal("IDRequired must be true after markIDRequired")
	}
	if calls != 1 {
		t.Fatalf("onIDRequired called %d times, want 1", calls)
	}
}
