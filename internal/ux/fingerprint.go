package ux

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"golang.org/x/text/unicode/norm"
)

func FingerprintFinding(finding Finding) string {
	value := strings.Join([]string{
		normalizeFindingText(finding.Category), normalizeFindingText(finding.RuleID),
		normalizeFindingText(finding.ScenarioID), normalizeFindingText(finding.Screen),
		normalizeFindingText(finding.ControlID), normalizeFindingText(finding.Expected),
		normalizeFindingText(finding.Actual),
	}, "\x00")
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func normalizeFindingText(value string) string {
	return norm.NFC.String(strings.Join(strings.Fields(value), " "))
}
