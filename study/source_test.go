package study

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

type failClose struct{ io.Reader }

func (failClose) Close() error { return errors.New("close failure") }

type failRead struct{}

func (failRead) Read([]byte) (int, error) { return 0, errors.New("read failure") }
func (failRead) Close() error             { return nil }
func makeArchive(t *testing.T, name, content string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte(content)); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestArchiveReadAndErrors(t *testing.T) {
	row := "1601510400000,1,2,1,2,1,1601510459999,1,1,1,1,0\n"
	b := makeArchive(t, "sample.csv", row)
	c, d, e := decodeArchive(io.NopCloser(bytes.NewReader(b)), "sample.zip", false)
	if e != nil || len(c) != 1 || d.Accepted != 1 {
		t.Fatal(c, d, e)
	}
	if _, _, e = decodeArchive(failClose{bytes.NewReader(b)}, "sample.zip", false); e == nil || !strings.Contains(e.Error(), "close failure") {
		t.Fatal(e)
	}
	if _, _, e = decodeArchive(failRead{}, "sample.zip", false); e == nil || !strings.Contains(e.Error(), "read failure") {
		t.Fatal(e)
	}
	if _, _, e = decodeArchive(io.NopCloser(bytes.NewReader(b)), "wrong.zip", false); e == nil {
		t.Fatal("wrong archive member accepted")
	}
	if _, _, e = decodeArchive(io.NopCloser(bytes.NewReader(b)), "sample.zip", true); e == nil {
		t.Fatal("incorrect timestamp unit accepted")
	}
	if _, _, e = decodeArchive(io.NopCloser(strings.NewReader("not a zip")), "sample.zip", false); e == nil {
		t.Fatal("invalid zip accepted")
	}
}
