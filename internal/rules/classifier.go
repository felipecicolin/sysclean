package rules

import (
	"path/filepath"
	"strings"
	"time"
)

type Classifier struct {
	Now            time.Time
	LargeFileBytes int64
	OldFileAge     time.Duration
	Profile        Profile
	Rules          []Rule
}

func DefaultClassifier(now time.Time, profile Profile) Classifier {
	return Classifier{
		Now:            now,
		LargeFileBytes: 200 * 1024 * 1024,
		OldFileAge:     90 * 24 * time.Hour,
		Profile:        NormalizeProfile(profile),
		Rules:          defaultRules(),
	}
}

func (c Classifier) Classify(file FileInfo) (Finding, bool) {
	if file.Size < 0 || ignoredSystemFile(file.Path) {
		return Finding{}, false
	}
	ctx := c.context(file)
	for _, rule := range c.rules() {
		match, ok := rule.Match(file, ctx)
		if ok && profileAllows(c.Profile, match.Category, ctx.NormalizedPath) {
			return c.finding(file, ctx, match), true
		}
	}
	return Finding{}, false
}

func (c Classifier) context(file FileInfo) Context {
	now := c.Now
	if now.IsZero() {
		now = time.Now()
	}
	path := strings.ToLower(filepath.ToSlash(file.Path))
	return Context{
		Now:            now,
		Age:            now.Sub(file.ModTime),
		NormalizedPath: path,
		Ext:            filepath.Ext(path),
		LargeFileBytes: c.LargeFileBytes,
		OldFileAge:     c.OldFileAge,
		Profile:        NormalizeProfile(c.Profile),
	}
}

func (c Classifier) rules() []Rule {
	if len(c.Rules) > 0 {
		return c.Rules
	}
	return defaultRules()
}

func (c Classifier) finding(file FileInfo, ctx Context, match Match) Finding {
	return Finding{
		Path:       file.Path,
		SizeBytes:  file.Size,
		AgeDays:    int(ctx.Age.Hours() / 24),
		Category:   match.Category,
		Origin:     file.Origin,
		Risk:       match.Risk,
		Reason:     match.Reason,
		Suggestion: match.Suggestion,
	}
}
