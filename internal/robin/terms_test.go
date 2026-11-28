package robin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/sam/gemini-remote-linux/internal/auth"
	"github.com/sam/gemini-remote-linux/internal/config"
	"github.com/sam/gemini-remote-linux/internal/proto"
)

type termsRoundTripper func(*http.Request) (*http.Response, error)

func (f termsRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTermsRPCOnlyAcceptsTheExactReviewedCurrentContent(t *testing.T) {
	// Synthetic credentials, isolated from the installed account and all network.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	manager := auth.NewManager()
	if err := manager.ImportToken(context.Background(), "test-only-local-credential"); err != nil {
		t.Fatal(err)
	}
	acceptCalls := 0
	getCalls := 0
	version := int32(9)
	client := &Client{cfg: &config.Config{Locale: "zh-CN", TimeZone: "Asia/Shanghai"}, authMgr: manager}
	client.h2Client = &http.Client{Transport: termsRoundTripper(func(r *http.Request) (*http.Response, error) {
		var payload []byte
		switch r.URL.Path {
		case PathGetTermsOfService:
			getCalls++
			b := proto.NewBuilder()
			b.AppendInt32(1, version)
			b.AppendInt32(2, version)
			payload = b.Bytes()
		case PathAcceptTermsOfService:
			acceptCalls++
			req, err := ReadGRPCFrame(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			fields, _ := proto.ParseFields(req)
			for _, field := range fields {
				if field.Num == 6 && field.Varint != uint64(version) {
					t.Fatal("wrong version was accepted")
				}
				if field.Num == 8 || field.Num == 9 || field.Num >= 11 {
					t.Fatal("unexpected extra consent")
				}
			}
		default:
			t.Fatalf("unexpected RPC %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/grpc"}}, Trailer: http.Header{"Grpc-Status": {"0"}}, Body: io.NopCloser(bytes.NewReader(FrameGRPC(payload)))}, nil
	})}
	reviewed, err := client.GetTermsOfService(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetTermsOfService(context.Background()); err != nil {
		t.Fatal(err)
	}
	if getCalls != 1 || acceptCalls != 0 {
		t.Fatal("read-only terms retrieval did not reuse cache, or accepted automatically")
	}
	version = 10
	if err := client.AcceptTermsOfService(context.Background(), reviewed); !errors.Is(err, ErrTermsChanged) {
		t.Fatal("changed version was not rejected")
	}
	if acceptCalls != 0 {
		t.Fatal("accepted a version the user never reviewed")
	}
	current, err := client.GetTermsOfService(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := client.AcceptTermsOfService(context.Background(), current); err != nil {
		t.Fatal(err)
	}
	if acceptCalls != 1 {
		t.Fatal("explicit consent should make exactly one acceptance RPC")
	}
	changed := *current
	changed.Intro = "new content under the same version"
	if SameTerms(current, &changed) {
		t.Fatal("content change under the same version was not detected")
	}
}
