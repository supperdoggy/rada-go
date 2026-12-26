package parser

import (
	"context"
	"testing"
)

func TestVotingFrameSummary(t *testing.T) {
	const procedure = `<div class="event vote"><div class="full">про розгляд</div><div class="polling-points">За 110 Проти 5</div></div>`
	const first = `<div class="event vote"><div class="full"><b>у другому читанні та в цілому</b></div><div class="polling-points">За 233 Проти 37</div></div>`
	const last = `<div class="event vote"><div class="full"><b>в цілому з урахуванням пропозицій</b></div><div class="polling-points">За 248 Проти 8</div></div>`
	parser := NewVotingResultsHTMLParser(NewGoqueryLoader())
	for html, want := range map[string]string{procedure: "", procedure + first: "233", procedure + first + last: "248"} {
		items, err := parser.Parse(context.Background(), []byte(html))
		if err != nil {
			t.Fatal(err)
		}
		if want == "" && len(items) == 0 {
			continue
		}
		if len(items) != 2 || items[0].Value != want {
			t.Fatalf("expected %q affirmative votes, got %+v", want, items)
		}
	}
}
