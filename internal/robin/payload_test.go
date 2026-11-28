package robin

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"strings"
	"testing"
)

func TestBoundedPayloadRejectsExpandedContent(t *testing.T) {
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	_, _ = w.Write(bytes.Repeat([]byte("a"), 1<<20))
	_ = w.Close()
	r, err := gzip.NewReader(&compressed)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if data, err := readBoundedPayload(r, 1024); err == nil || data != nil {
		t.Fatal("expanded payload exceeded the memory limit")
	}
	if data, err := readBoundedPayload(strings.NewReader("hello"), 5); err != nil || string(data) != "hello" {
		t.Fatal("exact-size payload was rejected")
	}
}

func TestGRPCCompressedFramesAndPrivateErrorHandling(t *testing.T) {
	for _, kind := range []string{"gzip", "zlib", "deflate"} {
		var buf bytes.Buffer
		switch kind {
		case "gzip":
			w := gzip.NewWriter(&buf)
			_, _ = w.Write([]byte("hello"))
			_ = w.Close()
		case "zlib":
			w := zlib.NewWriter(&buf)
			_, _ = w.Write([]byte("hello"))
			_ = w.Close()
		case "deflate":
			w, _ := flate.NewWriter(&buf, flate.DefaultCompression)
			_, _ = w.Write([]byte("hello"))
			_ = w.Close()
		}
		frame := FrameGRPC(buf.Bytes())
		frame[0] = 1
		got, err := ReadGRPCFrame(bytes.NewReader(frame))
		if err != nil || string(got) != "hello" {
			t.Fatalf("%s frame failed: %v", kind, err)
		}
	}
	frame := FrameGRPC([]byte("private-payload-must-not-appear-in-errors"))
	frame[0] = 1
	if _, err := ReadGRPCFrame(bytes.NewReader(frame)); err == nil || strings.Contains(err.Error(), "private-payload") || strings.Contains(err.Error(), "hex=") {
		t.Fatal("invalid payload was accepted or disclosed")
	}
}
