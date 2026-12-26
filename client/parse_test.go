package client

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParseSearchHTML_Golden(t *testing.T) {
	c := NewClient()
	html := readFixture(t, "search_v1_fixture.html")

	got, err := c.ParseSearchHTML(context.Background(), html)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertGoldenJSON(t, got, "search_v1_fixture.golden.json")
}

func TestParseLawProjectHTML_Golden(t *testing.T) {
	c := NewClient()
	html := readRepoFixture(t, "57707.html")

	got, err := c.ParseLawProjectHTML(context.Background(), html)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertGoldenJSON(t, got, "law_v1_fixture.golden.json")
}

func TestParseLawProjectHTML_CurrentCardLabels(t *testing.T) {
	const html = `<div class="wrap-body">
		<div class="around-create card-zakonoproektu"><div class="info">
			<div class="row"><div class="font-weight-bold">Ініціатор(и) законопроєкту:</div><div class="col">Sponsor</div></div>
			<div class="row"><div class="font-weight-bold">Рубрика законопроєкту:</div><div class="col">Topic</div></div>
			<div class="row"><div class="font-weight-bold">Текст законопроєкту та супровідні документи:</div><div class="col"><a href="/file">Text</a></div></div>
			<div class="row"><div class="font-weight-bold">Номер, дата акта:</div><div class="col">126-IX</div></div>
		</div></div>
		<div id="nav-tab5"><iframe src="/timeline"></iframe></div>
		<div id="nav-tab6"><iframe src="/votes"></iframe></div>
	</div>`
	got, err := NewClient().ParseLawProjectHTMLString(context.Background(), html)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Initiators) == 0 || got.Category == "" || len(got.Documents) == 0 || got.Act == nil || got.ChronologyURL == "" || got.VotingResults == nil {
		t.Fatalf("incomplete bill evidence: %+v", got)
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "testdata", name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return content
}

func readRepoFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return content
}

func assertGoldenJSON(t *testing.T, payload any, goldenName string) {
	t.Helper()

	got, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	goldenPath := filepath.Join("..", "testdata", goldenName)
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden %s: %v", goldenPath, err)
	}

	if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
		t.Fatalf("golden mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", goldenPath, got, want)
	}
}
