package scan

import "regexp"

// Pattern defines a secret pattern to search for.
type Pattern struct {
	Name       string
	Regex      *regexp.Regexp
	Severity   Severity
	Confidence int // 0-100
}

// DefaultPatterns returns the built-in secret patterns.
func DefaultPatterns() []Pattern {
	return []Pattern{
		{
			Name:       "AWS Access Key ID",
			Regex:      regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
			Severity:   SeverityCritical,
			Confidence: 95,
		},
		{
			// Requires canonical AWS key names to avoid false positives on
			// SHA1 hashes, HMAC signatures, and config values near "aws_*".
			Name:       "AWS Secret Access Key",
			Regex:      regexp.MustCompile(`(?i)(aws_secret_access_key|aws_secret_key|secret_access_key)\s*[:=]\s*["']?([A-Za-z0-9/+=]{40})["']?`),
			Severity:   SeverityCritical,
			Confidence: 85,
		},
		{
			Name:       "GitHub PAT (classic)",
			Regex:      regexp.MustCompile(`ghp_[A-Za-z0-9_]{36}`),
			Severity:   SeverityCritical,
			Confidence: 95,
		},
		{
			Name:       "GitHub PAT (fine-grained)",
			Regex:      regexp.MustCompile(`github_pat_[A-Za-z0-9_]{22,}`),
			Severity:   SeverityCritical,
			Confidence: 95,
		},
		{
			Name:       "Generic API Key",
			Regex:      regexp.MustCompile(`(?i)(api[_-]?key|apikey)\s*[:=]\s*["']?([A-Za-z0-9_\-]{16,})["']?`),
			Severity:   SeverityHigh,
			Confidence: 60,
		},
		{
			Name:       "Generic Secret",
			Regex:      regexp.MustCompile(`(?i)(secret|password|passwd|pwd)\s*[:=]\s*["']?([A-Za-z0-9_!@#$%^&*\-]{8,})["']?`),
			Severity:   SeverityHigh,
			Confidence: 50,
		},
		{
			Name:       "Bearer Token",
			Regex:      regexp.MustCompile(`(?i)bearer\s+([A-Za-z0-9_\-\.]{20,})`),
			Severity:   SeverityHigh,
			Confidence: 75,
		},
		{
			Name:       "Private Key",
			Regex:      regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`),
			Severity:   SeverityCritical,
			Confidence: 100,
		},
		{
			Name:       "Slack Token",
			Regex:      regexp.MustCompile(`xox[baprs]-[0-9]{10,13}-[0-9]{10,13}([a-zA-Z0-9-]{24,})?`),
			Severity:   SeverityHigh,
			Confidence: 90,
		},
		{
			Name:       "OpenAI API Key",
			Regex:      regexp.MustCompile(`sk-[A-Za-z0-9]{20,}`),
			Severity:   SeverityCritical,
			Confidence: 85,
		},
	}
}
