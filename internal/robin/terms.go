package robin

import (
	"context"
	"errors"
	"time"

	"github.com/sam/gemini-remote-linux/internal/proto"
)

const (
	PathGetTermsOfService    = "/assistant.mobile.robin.RobinService/GetTermsOfServiceVersion"
	PathAcceptTermsOfService = "/assistant.mobile.robin.RobinService/AcceptTermsOfService"
)

var ErrTermsChanged = errors.New("terms changed; review the current version again")

func (c *Client) fetchTermsOfService(ctx context.Context) (*proto.TermsOfService, error) {
	lang := c.locale()
	raw, err := c.invokeUnary(ctx, PathGetTermsOfService, proto.EncodeGetTermsOfServiceRequest(lang, c.buildChatMetadata()))
	if err != nil {
		return nil, err
	}
	terms, err := proto.DecodeTermsOfServiceResponse(raw)
	if err != nil {
		return nil, err
	}
	terms.Language = lang
	return terms, nil
}

// Read-only; uses the existing connection pool and cancellation-isolated cache.
func (c *Client) GetTermsOfService(ctx context.Context) (*proto.TermsOfService, error) {
	return c.termsCache.GetOrDo(ctx, time.Minute, c.fetchTermsOfService)
}

// Called only by the explicit local consent endpoint. Never called on login,
// initial synchronization, an error, or an ordinary chat request.
func (c *Client) AcceptTermsOfService(ctx context.Context, reviewed *proto.TermsOfService) error {
	current, err := c.fetchTermsOfService(ctx)
	if err != nil {
		return err
	}
	if !SameTerms(current, reviewed) {
		c.termsCache.Invalidate()
		return ErrTermsChanged
	}
	_, err = c.invokeUnary(ctx, PathAcceptTermsOfService, proto.EncodeAcceptTermsOfServiceRequest(current, c.buildChatMetadata(), time.Now()))
	if err == nil {
		c.userStatusCache.Invalidate()
		c.userProfileCache.Invalidate()
		c.termsCache.Invalidate()
	}
	return err
}

func SameTerms(a, b *proto.TermsOfService) bool {
	if a == nil || b == nil || a.Version != b.Version || a.VersionNumber != b.VersionNumber || a.Language != b.Language || a.Title != b.Title || a.Intro != b.Intro || a.ShortText != b.ShortText || a.PrivacyURL != b.PrivacyURL || len(a.Sections) != len(b.Sections) {
		return false
	}
	for i, section := range a.Sections {
		other := b.Sections[i]
		if section.Heading != other.Heading || len(section.Paragraphs) != len(other.Paragraphs) {
			return false
		}
		for j, paragraph := range section.Paragraphs {
			if paragraph != other.Paragraphs[j] {
				return false
			}
		}
	}
	return true
}
