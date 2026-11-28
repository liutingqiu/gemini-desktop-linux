package localapi

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sam/gemini-remote-linux/internal/proto"
	"github.com/sam/gemini-remote-linux/internal/robin"
)

type termsReview struct {
	Terms     *proto.TermsOfService `json:"terms"`
	Token     string                `json:"review_token"`
	ExpiresAt time.Time             `json:"expires_at"`
}

func (s *Server) handleGetTerms(w http.ResponseWriter, r *http.Request) {
	terms, err := s.robinCli.GetTermsOfService(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	s.termsMu.Lock()
	defer s.termsMu.Unlock()
	if s.termsReview == nil || time.Now().After(s.termsReview.ExpiresAt) || !robin.SameTerms(s.termsReview.Terms, terms) {
		var nonce [32]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			writeError(w, http.StatusInternalServerError, errors.New("could not prepare terms review"))
			return
		}
		s.termsReview = &termsReview{Terms: terms, Token: hex.EncodeToString(nonce[:]), ExpiresAt: time.Now().Add(10 * time.Minute)}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.termsReview)
}

type termsConsent struct {
	Confirmed     bool   `json:"confirmed"`
	ReviewToken   string `json:"review_token"`
	Version       int32  `json:"version"`
	VersionNumber int32  `json:"version_number"`
}

func (s *Server) handleAcceptTerms(w http.ResponseWriter, r *http.Request) {
	// A website must not be able to trigger local consent through a form POST.
	if origin := r.Header.Get("Origin"); origin != "" || !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeError(w, http.StatusForbidden, errors.New("explicit local JSON consent required"))
		return
	}
	var consent termsConsent
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&consent); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid consent request"))
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, errors.New("invalid consent request"))
		return
	}
	s.termsMu.Lock()
	review := s.termsReview
	if !validTermsConsent(review, consent, time.Now()) {
		s.termsMu.Unlock()
		writeError(w, http.StatusConflict, errors.New("review current terms and confirm before accepting"))
		return
	}
	// Consume the review token once. No background task or retry auto-consents.
	s.termsReview = nil
	s.termsMu.Unlock()
	if err := s.robinCli.AcceptTermsOfService(r.Context(), review.Terms); err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, robin.ErrTermsChanged) {
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	// RPC success is not represented as a successful chat; the UI must resync.
	writeJSON(w, http.StatusOK, map[string]bool{"accepted": true})
}

func validTermsConsent(review *termsReview, consent termsConsent, now time.Time) bool {
	return review != nil && review.Terms != nil && consent.Confirmed &&
		now.Before(review.ExpiresAt) && len(review.Token) == 64 &&
		subtle.ConstantTimeCompare([]byte(review.Token), []byte(consent.ReviewToken)) == 1 &&
		review.Terms.Version == consent.Version && review.Terms.VersionNumber == consent.VersionNumber
}
