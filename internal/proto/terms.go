package proto

import (
	"fmt"
	"time"
)

// These field numbers come from the official client's protobuf descriptors.
// Response metadata is deliberately excluded from the local UI response.
type TermsSection struct {
	Heading    string   `json:"heading"`
	Paragraphs []string `json:"paragraphs"`
}

type TermsOfService struct {
	Version       int32          `json:"version"`
	VersionNumber int32          `json:"version_number"`
	Language      string         `json:"language"`
	Title         string         `json:"title"`
	Intro         string         `json:"intro"`
	Sections      []TermsSection `json:"sections"`
	ShortText     string         `json:"short_text"`
	PrivacyURL    string         `json:"privacy_url"`
}

func EncodeGetTermsOfServiceRequest(language string, metadata []byte) []byte {
	b := NewBuilder()
	b.AppendString(1, language)
	b.AppendMessage(2, metadata)
	return b.Bytes()
}

func DecodeTermsOfServiceResponse(data []byte) (*TermsOfService, error) {
	fields, err := ParseFields(data)
	if err != nil {
		return nil, err
	}
	out := &TermsOfService{Sections: []TermsSection{}}
	for _, f := range fields {
		switch f.Num {
		case 1, 2:
			if f.WireType != WireVarint || f.Varint > 2147483647 {
				return nil, fmt.Errorf("invalid terms version")
			}
			if f.Num == 1 {
				out.Version = int32(f.Varint)
			} else {
				out.VersionNumber = int32(f.Varint)
			}
		case 3:
			items, err := ParseFields(f.Bytes)
			if err != nil {
				return nil, fmt.Errorf("invalid terms content: %w", err)
			}
			for _, item := range items {
				switch item.Num {
				case 1:
					out.Title = item.String()
				case 2:
					out.Intro = item.String()
				case 4:
					out.ShortText = item.String()
				case 5:
					out.PrivacyURL = item.String()
				case 3:
					parts, err := ParseFields(item.Bytes)
					if err != nil {
						return nil, fmt.Errorf("invalid terms section: %w", err)
					}
					section := TermsSection{Paragraphs: []string{}}
					for _, part := range parts {
						if part.Num == 1 {
							section.Heading = part.String()
						} else if part.Num == 2 {
							section.Paragraphs = append(section.Paragraphs, part.String())
						}
					}
					out.Sections = append(out.Sections, section)
				}
			}
		}
	}
	if out.Version <= 0 || out.VersionNumber <= 0 {
		return nil, fmt.Errorf("server did not supply a valid terms version")
	}
	return out, nil
}

// Accept only the main Gemini terms shown to the user. Do not opt in to
// personal results, Live, Remy, MCP, parental controls, or pre-accept metadata.
func EncodeAcceptTermsOfServiceRequest(terms *TermsOfService, metadata []byte, now time.Time) []byte {
	b := NewBuilder()
	b.AppendInt32(1, terms.Version)
	b.AppendString(2, terms.Language)
	b.AppendString(4, "gemini-desktop-linux")
	b.AppendInt32(5, ClientTypeMacOS)
	b.AppendInt32(6, terms.VersionNumber)
	b.AppendMessage(7, metadata)
	b.AppendMessage(10, EncodeTimestamp(now))
	return b.Bytes()
}
