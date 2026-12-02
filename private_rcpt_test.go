package smtp_test

import (
	"io"
	"strings"
	"testing"

	"github.com/emersion/go-smtp"
)

// A private RCPT parameter is advertised and taken only by a server that
// lists it; another server refuses it as unknown.
func TestServerPrivateRcptParams(t *testing.T) {
	for _, listed := range []bool{true, false} {
		be, s, c, scanner, caps := testServerEhlo(t, func(s *smtp.Server) {
			if listed {
				s.PrivateRcptParams = []string{"XTOKEN"}
			}
		})
		if _, ok := caps["XTOKEN"]; ok != listed {
			t.Errorf("listed=%v: XTOKEN advertised=%v", listed, ok)
		}
		io.WriteString(c, "MAIL FROM:<a@example.com>\r\n")
		scanner.Scan()
		io.WriteString(c, "RCPT TO:<u@example.com> xtoken=tok-1\r\n")
		scanner.Scan()
		if got := strings.HasPrefix(scanner.Text(), "250 "); got != listed {
			t.Errorf("listed=%v: RCPT with XTOKEN answered %q", listed, scanner.Text())
		}
		if listed {
			io.WriteString(c, "RCPT TO:<v@example.com>\r\n")
			scanner.Scan()
			io.WriteString(c, "DATA\r\n")
			scanner.Scan()
			io.WriteString(c, "Subject: x\r\n\r\nbody\r\n.\r\n")
			scanner.Scan()
			if len(be.anonmsgs) != 1 {
				t.Fatalf("messages: %d", len(be.anonmsgs))
			}
			opts := be.anonmsgs[0].RcptOpts
			if got := opts[0].Private["XTOKEN"]; got != "tok-1" {
				t.Errorf("first recipient's XTOKEN = %q, want tok-1", got)
			}
			if opts[1].Private != nil {
				t.Errorf("second recipient carries %v, want none", opts[1].Private)
			}
		}
		c.Close()
		s.Close()
	}
}
