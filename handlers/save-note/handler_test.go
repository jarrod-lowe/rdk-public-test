package savenote

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// memory is a bucket in memory.
type memory struct {
	objects map[string][]byte
	err     error
}

func (m *memory) PutObject(_ context.Context, in *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if m.err != nil {
		return nil, m.err
	}
	b, err := io.ReadAll(in.Body)
	if err != nil {
		return nil, err
	}
	m.objects[*in.Bucket+"/"+*in.Key] = b
	return &s3.PutObjectOutput{}, nil
}

func (m *memory) GetObject(_ context.Context, in *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	b, ok := m.objects[*in.Bucket+"/"+*in.Key]
	if !ok {
		return nil, errors.New("no such key")
	}
	return &s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(b))}, nil
}

func TestHandleSavesAndReturnsTheNote(t *testing.T) {
	m := &memory{objects: map[string][]byte{}}
	h := &Handler{bucket: "b", store: m}
	got, err := h.Handle(context.Background(), Note{ID: "first", Text: "  one two\nthree "})
	if err != nil {
		t.Fatal(err)
	}
	want := Saved{ID: "first", Words: 3, Text: "  one two\nthree ", Key: "notes/first.json"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, ok := m.objects["b/notes/first.json"]; !ok {
		t.Error("the note is not in the bucket")
	}
}

func TestHandleRefusesABadID(t *testing.T) {
	m := &memory{objects: map[string][]byte{}}
	for _, id := range []string{"", "../x", "Upper"} {
		if _, err := (&Handler{bucket: "b", store: m}).Handle(context.Background(), Note{ID: id}); err == nil {
			t.Errorf("id %q was accepted", id)
		}
	}
	if len(m.objects) != 0 {
		t.Error("a refused note was saved")
	}
}

func TestHandleReportsAFailedSave(t *testing.T) {
	failed := errors.New("denied")
	h := &Handler{bucket: "b", store: &memory{err: failed}}
	if _, err := h.Handle(context.Background(), Note{ID: "first"}); !errors.Is(err, failed) {
		t.Errorf("err = %v, want %v", err, failed)
	}
}
