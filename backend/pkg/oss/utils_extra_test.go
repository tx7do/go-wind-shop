package oss

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectFileType(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		wantMime string
		wantExt  string
	}{
		{"png", []byte("\x89PNG\r\n\x1a\nxxxx"), "image/png", ".png"},
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0}, "image/jpeg", ".jpg"},
		{"gif87a", []byte("GIF87a123456"), "image/gif", ".gif"},
		{"gif89a", []byte("GIF89a123456"), "image/gif", ".gif"},
		{"pdf", []byte("%PDF-1.7\n"), "application/pdf", ".pdf"},
		{"zip", []byte("PK\x03\x04\x14\x00"), "application/zip", ".zip"},
		{"mp4", []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, "video/mp4", ".mp4"},
		{"mp3_id3", []byte("ID3\x03\x00"), "audio/mpeg", ".mp3"},
		{"mp3_frame", []byte{0xFF, 0xFB, 0x90, 0x00}, "audio/mpeg", ".mp3"},
		{"wav", []byte("RIFF\x00\x00\x00\x00WAVEfmt "), "audio/wav", ".wav"},
		{"bmp", []byte("BM\x00\x00\x00\x00"), "image/bmp", ".bmp"},
		{"plain_text", []byte("hello world"), "text/plain; charset=utf-8", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ext := DetectFileType(tc.data)
			assert.Equal(t, tc.wantMime, mime)
			if tc.wantExt != "" {
				assert.Equal(t, tc.wantExt, ext)
			}
		})
	}
}

func TestGenerateFileAndObjectNames(t *testing.T) {
	content := []byte("sample-content")

	u1 := GenerateFileName(content, ".png", GenerateFileNameTypeUUID)
	assert.Contains(t, u1, ".png")
	u2 := GenerateFileName(content, "", GenerateFileNameTypeUUID)
	assert.NotContains(t, u2, ".")

	h1 := GenerateFileName(content, "jpg", GenerateFileNameTypeContentSHA256)
	h2 := GenerateFileName(content, "jpg", GenerateFileNameTypeContentSHA256)
	assert.Equal(t, h1, h2)
	assert.Contains(t, h1, ".jpg")
	assert.NotContains(t, GenerateFileName(content, "", GenerateFileNameTypeContentSHA256), ".")

	hmac1 := GenerateFileName(content, ".txt", GenerateFileNameTypeHMACContent)
	hmac2 := GenerateFileName(content, ".txt", GenerateFileNameTypeHMACContent)
	assert.Equal(t, hmac1, hmac2)
	assert.Contains(t, hmac1, ".txt")
	assert.NotContains(t, GenerateFileName(content, "", GenerateFileNameTypeHMACContent), ".")

	tb := GenerateFileName(content, ".log", GenerateFileNameTypeTimeBase)
	assert.Contains(t, tb, ".log")
	assert.NotContains(t, GenerateFileName(content, "", GenerateFileNameTypeTimeBase), ".")

	def := GenerateFileName(content, "bin", GenerateFileNameType("unknown"))
	assert.Contains(t, def, ".bin")

	obj := GenerateObjectName("/uploads/2026/", content, ".png", GenerateFileNameTypeContentSHA256)
	assert.True(t, len(obj) > len("uploads/2026/"))
	assert.Equal(t, "uploads/2026/", obj[:len("uploads/2026/")])

	objNoDir := GenerateObjectName("/", content, ".png", GenerateFileNameTypeContentSHA256)
	assert.NotContains(t, objNoDir, "/")

	ensured := EnsureObjectName("docs", "report.PDF", "", content, "")
	assert.Contains(t, ensured, "docs/")
	assert.Contains(t, ensured, ".pdf")
}

func TestExtractAndEnsureFileExtension(t *testing.T) {
	assert.Equal(t, "png", ExtractFileExtension("photo.PNG"))
	assert.Equal(t, "", ExtractFileExtension(".gitignore"))
	assert.Equal(t, "", ExtractFileExtension("noext"))

	assert.Equal(t, "jpg", EnsureFileExtension("a.JPG", "", nil))
	assert.Equal(t, ".png", EnsureFileExtension("noext", "image/png", nil))
	assert.Equal(t, "png", EnsureFileExtension("noext", "", []byte("\x89PNG\r\n\x1a\nxxxx")))
	assert.Equal(t, "bin", EnsureFileExtension("noext", "", []byte{0x01, 0x02, 0x03}))

	// JoinObjectName with nil fileName / nil filePath
	obj, name := JoinObjectName("image/jpeg", nil, nil)
	require.NotEmpty(t, name)
	assert.Equal(t, name, obj)
}
