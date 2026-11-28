package localapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sam/gemini-remote-linux/internal/proto"
)

func TestConsentRequiresReviewedCurrentVersionAndExplicitConfirmation(t *testing.T) {
	now := time.Now()
	token := strings.Repeat("a", 64)
	review := &termsReview{Terms: &proto.TermsOfService{Version: 9, VersionNumber: 9}, Token: token, ExpiresAt: now.Add(time.Minute)}
	consent := termsConsent{Confirmed: true, ReviewToken: token, Version: 9, VersionNumber: 9}
	if !validTermsConsent(review, consent, now) {
		t.Fatal("reviewed explicit consent should be valid")
	}
	for _, change := range []func(*termsConsent){
		func(c *termsConsent) { c.Confirmed = false },
		func(c *termsConsent) { c.ReviewToken = "" },
		func(c *termsConsent) { c.ReviewToken = strings.Repeat("b", 64) },
		func(c *termsConsent) { c.Version++ },
		func(c *termsConsent) { c.VersionNumber++ },
	} {
		invalid := consent
		change(&invalid)
		if validTermsConsent(review, invalid, now) {
			t.Fatal("invalid consent passed validation")
		}
	}
	if validTermsConsent(nil, consent, now) || validTermsConsent(review, consent, now.Add(2*time.Minute)) {
		t.Fatal("missing or expired review was accepted")
	}
}

func TestConsentEndpointNeverAcceptsWithoutReview(t *testing.T) {
	// A nil Robin client would panic if any invalid input reached the RPC.
	s := &Server{}
	for _, body := range []string{"{}", `{"confirmed":false}`, `{"confirmed":true,"version":9,"version_number":9}`, `{"confirmed":true} {}`, `{"confirmed":true,"unexpected":1}`} {
		r := httptest.NewRequest(http.MethodPost, "/v1/terms/accept", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handleAcceptTerms(w, r)
		if w.Code < 400 {
			t.Fatal("unreviewed consent was accepted")
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/terms/accept", strings.NewReader(`{"confirmed":true}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	s.handleAcceptTerms(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatal("browser-origin consent was not refused")
	}
}
