package dataset

import (
	"bytes"
	"strings"
	"testing"
)

// TestInspect checks the exact report layout and that only low-cardinality columns are summarized.
func TestInspect(t *testing.T) {
	in := "url,label,id\nhttp://a.example/x,0,1\nhttp://b.example,1,2\nhttp://c.example,0,3\nhttp://d.example,1,4\nhttp://e.example,0,5\nhttp://f.example,1,6\n"
	want := `kolom: 3
  [0] url
  [1] label
  [2] id
baris data: 6
3 baris pertama:
  1. [http://a.example/x 0 1]
  2. [http://b.example 1 2]
  3. [http://c.example 0 3]
nilai unik (<= 5) per kolom dari 6 baris pertama:
  [1] label
    "0": 3
    "1": 3
`

	var got bytes.Buffer
	if err := Inspect(strings.NewReader(in), &got); err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if got.String() != want {
		t.Errorf("Inspect() =\n%s\nwant\n%s", got.String(), want)
	}
}

// TestInspectStripsBOM keeps the first column name usable when the file starts with a BOM.
func TestInspectStripsBOM(t *testing.T) {
	var got bytes.Buffer
	if err := Inspect(strings.NewReader("\ufeffurl\nhttp://a.example\n"), &got); err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if strings.Contains(got.String(), "\ufeff") {
		t.Errorf("Inspect() kept BOM:\n%s", got.String())
	}
}

// TestInspectEmpty rejects a CSV without a header.
func TestInspectEmpty(t *testing.T) {
	if err := Inspect(strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("Inspect() error = nil, want error")
	}
}
