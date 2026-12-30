package ux

import (
	"strings"
	"testing"
)

func TestEvaluateCriterionAtIgnoresInlineStyleTagsInPreview(t *testing.T) {
	const fuzzyTaggedValue = `Existing task

TSK-01MAPFJKHFQ4QFCV38H6Z0HPMW · task · priority 20

The [#008080]t[-][#008080]a[-][#008080]s[-][#008080]k[-] used by the fuzzy-search scenario.`
	const markdownTaggedValue = `Existing task

TSK-01MAPFJKHFQ4QFCV38H6Z0HPMW · task · priority 20

[#000000:][-:-:-][#000000::-][-:-:-][#000000::-]The task used by the fuzzy-search[-:-:-][#000000::-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][-:-:-]
[-:-:-][#000000::-][-:-:-][#000000::-]scenario.[-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-]
`

	criterion := SuccessCriteria{
		ID:        "preview_follows_result",
		ControlID: "search.preview",
		Expected:  "The task used by the fuzzy-search scenario.",
		Page:      "search",
	}
	for name, value := range map[string]string{"fuzzy": fuzzyTaggedValue, "markdown": markdownTaggedValue} {
		t.Run(name, func(t *testing.T) {
			snapshot := UXSnapshot{
				Page: "search",
				Controls: []ControlSnapshot{{
					ControlID: "search.preview", Role: "preview", Label: "Preview", Value: value, Visible: true, Enabled: true,
				}},
			}
			achieved, actual := EvaluateCriterionAt(criterion, snapshot)
			if !achieved {
				t.Fatalf("tagged preview did not match plain expected text; actual = %q", actual)
			}
			if !strings.Contains(CompactText(actual), CompactText(criterion.Expected)) {
				t.Fatalf("actual value does not compact-match expected: %q", actual)
			}
		})
	}

	mismatch := criterion
	mismatch.Expected = "Different description entirely"
	snapshot := UXSnapshot{Page: "search", Controls: []ControlSnapshot{{ControlID: "search.preview", Value: fuzzyTaggedValue, Visible: true}}}
	if achieved, _ := EvaluateCriterionAt(mismatch, snapshot); achieved {
		t.Fatal("unrelated expected text matched after tag stripping")
	}
}

func TestCompactTextPreservesLiteralBracketsAndStripsStyleTags(t *testing.T) {
	styled := "[::b][#800080]Delete task[-][::-] [red not a style tag]"
	if got := CompactText(styled); got != "Deletetask[rednotastyletag]" {
		t.Fatalf("CompactText styled = %q", got)
	}
	literal := "Use [square] and [label](https://example.test) brackets"
	if got := CompactText(literal); !strings.Contains(got, "[square]") || !strings.Contains(got, "[label](https://example.test)") {
		t.Fatalf("literal brackets were stripped: %q", got)
	}
}
