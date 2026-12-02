package smtp

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// ForceORCPT sends ORCPT, and only ORCPT, to a server that did not announce
// DSN; without it nothing DSN is sent there.
func TestClientForceORCPT(t *testing.T) {
	opts := &RcptOptions{OriginalRecipientType: DSNAddressTypeRFC822, OriginalRecipient: "first@example.com", Notify: []DSNNotify{DSNNotifyNever}}
	cases := []struct {
		name  string
		force bool
		want  string
	}{
		{"forced", true, "RCPT TO:<u@example.com> ORCPT=RFC822;first@example.com\r\n"},
		{"not forced", false, "RCPT TO:<u@example.com>\r\n"},
	}
	for _, c := range cases {
		var wrote bytes.Buffer
		var fake faker
		fake.ReadWriter = struct {
			io.Reader
			io.Writer
		}{strings.NewReader("220 hello\r\n250 ok\r\n"), &wrote}
		cl := NewClient(fake)
		cl.didHello = true
		cl.ext = map[string]string{}
		cl.ForceORCPT = c.force
		cl.Rcpt("u@example.com", opts)
		if got := wrote.String(); got != c.want {
			t.Errorf("%s: wrote %q, want %q", c.name, got, c.want)
		}
	}
}

// The client sends private parameters in name order, and refuses a value
// that would break the command line before writing anything.
func TestClientPrivateRcptParams(t *testing.T) {
	cases := []struct {
		name    string
		private map[string]string
		want    string
		wantErr bool
	}{
		{"two", map[string]string{"XB": "2", "xa": "1"}, "RCPT TO:<u@example.com> XA=1 XB=2\r\n", false},
		{"space", map[string]string{"XA": "a b"}, "", true},
		{"equals", map[string]string{"XA": "a=b"}, "", true},
		{"empty", map[string]string{"XA": ""}, "", true},
		{"control", map[string]string{"XA": "a\r\nQUIT"}, "", true},
	}
	for _, c := range cases {
		var wrote bytes.Buffer
		var fake faker
		fake.ReadWriter = struct {
			io.Reader
			io.Writer
		}{strings.NewReader("250 ok\r\n"), &wrote}
		cl := NewClient(fake)
		cl.didHello = true
		cl.ext = map[string]string{}
		err := cl.Rcpt("u@example.com", &RcptOptions{Private: c.private})
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err %v, wantErr %v", c.name, err, c.wantErr)
		}
		if got := wrote.String(); got != c.want {
			t.Errorf("%s: wrote %q, want %q", c.name, got, c.want)
		}
	}
}
