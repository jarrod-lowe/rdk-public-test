package savenote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/jarrod-lowe/rdk-public-test/rdk-managed/lambdaruntime"
)

// The compiler checks this line against the types in the rdk definition.
// If you change input or output there, this is where the error appears.
var _ lambdaruntime.Handler[Note, Saved] = (*Handler)(nil)

// store is the part of S3 that the handler uses, so that a test can stand in for it.
type store interface {
	PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

// Handler keeps notes in a bucket.
type Handler struct {
	bucket string
	store  store
}

var validID = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// New runs once per cold start.
func New(ctx context.Context) (*Handler, error) {
	bucket := os.Getenv("NOTES_BUCKET_NAME") // from the connection in rdk/save-note.yaml
	if bucket == "" {
		return nil, errors.New("NOTES_BUCKET_NAME is not set")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load the AWS configuration: %w", err)
	}
	return &Handler{bucket: bucket, store: s3.NewFromConfig(cfg)}, nil
}

// Handle counts the words of a note, keeps it in the bucket, and returns what the bucket
// then holds, so that a good answer shows that both writing and reading work.
func (h *Handler) Handle(ctx context.Context, in Note) (Saved, error) {
	if !validID.MatchString(in.ID) {
		return Saved{}, errors.New("id must be 1 to 64 lowercase letters, digits or dashes")
	}
	note := Saved{ID: in.ID, Words: len(strings.Fields(in.Text)), Text: in.Text, Key: "notes/" + in.ID + ".json"}
	body, err := json.Marshal(note)
	if err != nil {
		return Saved{}, fmt.Errorf("encode the note: %w", err)
	}
	if _, err := h.store.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(h.bucket), Key: aws.String(note.Key),
		Body: bytes.NewReader(body), ContentType: aws.String("application/json"),
	}); err != nil {
		return Saved{}, fmt.Errorf("save %s: %w", note.Key, err)
	}
	slog.InfoContext(ctx, "note saved", "key", note.Key, "words", note.Words)
	return h.read(ctx, note.Key)
}

func (h *Handler) read(ctx context.Context, key string) (Saved, error) {
	out, err := h.store.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(h.bucket), Key: aws.String(key)})
	if err != nil {
		return Saved{}, fmt.Errorf("read %s: %w", key, err)
	}
	defer func() { _ = out.Body.Close() }()
	var note Saved
	if err := json.NewDecoder(out.Body).Decode(&note); err != nil {
		return Saved{}, fmt.Errorf("decode %s: %w", key, err)
	}
	return note, nil
}
