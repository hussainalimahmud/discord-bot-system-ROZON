package services

import (
	"regexp"
	"strings"
	"unicode"

	"rozon-go-bot/internal/config"
)

type MessageAnalysis struct {
	IsToxic    bool
	IsGreeting bool
	IsFarewell bool
	IsPing     bool
	IsLogin    bool
	IsNobar    bool
	IsRules    bool
}

type TextFilterService struct {
	badWordRegex *regexp.Regexp
	sapaanRegex  *regexp.Regexp
	pamitRegex   *regexp.Regexp
}

func NewTextFilterService() *TextFilterService {
	return &TextFilterService{
		badWordRegex: regexp.MustCompile(`(?i)\b(` + strings.Join(config.KataBuruk, "|") + `)\b`),
		sapaanRegex:  regexp.MustCompile(`(?i)\b(` + strings.Join(config.KataSapaan, "|") + `)\b`),
		pamitRegex:   regexp.MustCompile(`(?i)\b(` + strings.Join(config.KataPamit, "|") + `)\b`),
	}
}

func NormalizeText(text string) string {
	var b strings.Builder
	b.Grow(len(text))

	for _, r := range text {
		lower := unicode.ToLower(r)
		switch lower {
		case '0':
			lower = 'o'
		case '1':
			lower = 'i'
		case '3':
			lower = 'e'
		case '4':
			lower = 'a'
		case '5':
			lower = 's'
		case '7':
			lower = 't'
		}

		if unicode.IsLetter(lower) || unicode.IsDigit(lower) {
			b.WriteRune(lower)
		} else {
			b.WriteRune(' ')
		}
	}

	return strings.Join(strings.Fields(b.String()), " ")
}

func (s *TextFilterService) Analyze(rawContent string) MessageAnalysis {
	trimmed := strings.ToLower(strings.TrimSpace(rawContent))
	normalized := NormalizeText(rawContent)

	return MessageAnalysis{
		IsToxic:    s.badWordRegex.MatchString(normalized),
		IsGreeting: s.sapaanRegex.MatchString(normalized),
		IsFarewell: s.pamitRegex.MatchString(normalized),
		IsPing:     trimmed == config.CommandPing,
		IsLogin:    trimmed == config.CommandLogin,
		IsNobar:    trimmed == config.CommandNobar,
		IsRules:    trimmed == config.CommandRules,
	}
}
