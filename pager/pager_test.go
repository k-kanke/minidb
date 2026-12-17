package pager

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"
)

func openTemp(t *testing.T) (*Pager, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return p, path
}

func fill(b byte) []byte { return bytes.Repeat([]byte{b}, PageSize) }

func TestNewFileHasOnlyMetaPage(t *testing.T) {
	p, _ := openTemp(t)
	defer p.Close()
	if got := p.NumPages(); got != 1 {
		t.Fatalf("NumPages = %d, want 1", got)
	}
}

func TestAllocateWriteRead(t *testing.T) {
	p, _ := openTemp(t)
	defer p.Close()

	id, err := p.AllocatePage()
	if err != nil {
		t.Fatal(err)
	}
	if id != 1 {
		t.Fatalf("first allocated id = %d, want 1", id)
	}

	// 確保直後はゼロ埋め
	buf := make([]byte, PageSize)
	if err := p.ReadPage(id, buf); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, make([]byte, PageSize)) {
		t.Fatal("new page is not zero-filled")
	}

	if err := p.WritePage(id, fill(0xAB)); err != nil {
		t.Fatal(err)
	}
	if err := p.ReadPage(id, buf); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, fill(0xAB)) {
		t.Fatal("read back mismatch")
	}
}

func TestPersistAcrossReopen(t *testing.T) {
	p, path := openTemp(t)
	for i := 0; i < 10; i++ {
		id, err := p.AllocatePage()
		if err != nil {
			t.Fatal(err)
		}
		if err := p.WritePage(id, fill(byte(id))); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}

	p2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()
	if got := p2.NumPages(); got != 11 {
		t.Fatalf("NumPages after reopen = %d, want 11", got)
	}
	buf := make([]byte, PageSize)
	for id := PageID(1); id <= 10; id++ {
		if err := p2.ReadPage(id, buf); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(buf, fill(byte(id))) {
			t.Fatalf("page %d content mismatch after reopen", id)
		}
	}
}

func TestErrors(t *testing.T) {
	p, _ := openTemp(t)
	defer p.Close()

	if err := p.ReadPage(5, make([]byte, PageSize)); !errors.Is(err, ErrPageOutOfRange) {
		t.Fatalf("out of range read: got %v", err)
	}
	if err := p.WritePage(0, make([]byte, 10)); !errors.Is(err, ErrBadBufferSize) {
		t.Fatalf("bad buffer: got %v", err)
	}
}
