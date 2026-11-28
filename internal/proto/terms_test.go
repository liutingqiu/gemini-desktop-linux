package proto

import (
	"testing"
	"time"
)

func TestTermsDecodingRetainsRealContent(t *testing.T) {
	section := NewBuilder()
	section.AppendString(1, "Heading")
	section.AppendString(2, "First paragraph")
	section.AppendString(2, "Second paragraph")
	content := NewBuilder()
	content.AppendString(1, "Terms")
	content.AppendString(2, "Introduction")
	content.AppendMessage(3, section.Bytes())
	content.AppendString(4, "Short terms")
	content.AppendString(5, "https://support.google.com/gemini?p=awb_phh")
	b := NewBuilder()
	b.AppendInt32(1, 9)
	b.AppendInt32(2, 9)
	b.AppendMessage(3, content.Bytes())
	b.AppendString(4, "private response metadata must not be exposed")
	got, err := DecodeTermsOfServiceResponse(b.Bytes())
	if err != nil || got.Title != "Terms" || got.VersionNumber != 9 || len(got.Sections) != 1 || len(got.Sections[0].Paragraphs) != 2 {
		t.Fatalf("terms content failed to decode: %v", err)
	}
}

func TestTermsRejectInvalidOrMissingVersion(t *testing.T) {
	for _, data := range [][]byte{nil, {0xff}, {8, 9}, {8, 9, 16, 0}, {10, 1, 9, 16, 9}} {
		if _, err := DecodeTermsOfServiceResponse(data); err == nil {
			t.Fatal("accepted invalid terms version")
		}
	}
}

func TestTermsConsentHasNoOptionalOrAutomaticOptIns(t *testing.T) {
	meta := EncodeChatRequestMetadata("zh-CN", "Asia/Shanghai", "")
	data := EncodeAcceptTermsOfServiceRequest(&TermsOfService{Version: 9, VersionNumber: 9, Language: "zh-CN"}, meta, time.Unix(1000, 0))
	fields, err := ParseFields(data)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[uint32]bool{1: true, 2: true, 4: true, 5: true, 6: true, 7: true, 10: true}
	for _, f := range fields {
		if !allowed[f.Num] {
			t.Fatalf("unexpected optional consent field %d", f.Num)
		}
	}
	if len(fields) != len(allowed) {
		t.Fatal("missing required consent fields")
	}
	metadataFields, _ := ParseFields(meta)
	for _, f := range metadataFields {
		// There must not be a pre_accept_tos_metadata field added here.
		if f.Num != 2 && f.Num != 3 && f.Num != 4 && f.Num != 5 && f.Num != 7 && f.Num != 19 {
			t.Fatal("unexpected metadata field")
		}
	}
}
