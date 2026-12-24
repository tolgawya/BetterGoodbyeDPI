// Package bundle finds the unmodified GoodbyeDPI files that ship next to the program
// and checks them against pinned SHA-256 hashes before they are used.
package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// File is one shipped file and the hash it must have.
type File struct {
	Name   string
	SHA256 string
}

// Files are the x86_64 files of GoodbyeDPI 0.2.3rc3 (goodbyedpi-0.2.3rc3-2.zip).
// Keep in sync with scripts/fetch-goodbyedpi.* and payload/README.md.
var Files = []File{
	{"goodbyedpi.exe", "8d412b094bb9c137ff25ba9a794d1122ecc84bb776debff6c249723a13cc31cd"},
	{"WinDivert.dll", "6110bfa44667405179c3e15e12af1b62037e447ed59b054b19042032995e6c7e"},
	{"WinDivert64.sys", "e69b5ba3f0cd6cfb2983e442636e7f0b342b61b15264b0328317d4559c82cf50"},
}

var (
	// ErrMissing: the file is in none of the folders (zip not extracted, or removed by an antivirus).
	ErrMissing = errors.New("file not found")
	// ErrChanged: the file exists but is not the original one.
	ErrChanged = errors.New("file does not match the original")
)

// Read returns the contents of f from the first folder that holds an intact copy.
// The returned bytes are the ones that were hashed, so callers should write these bytes
// instead of copying the file again.
func Read(f File, dirs ...string) ([]byte, error) {
	res := ErrMissing
	for _, d := range dirs {
		b, err := os.ReadFile(filepath.Join(d, f.Name))
		if err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) == f.SHA256 {
			return b, nil
		}
		res = ErrChanged
	}
	return nil, fmt.Errorf("%s: %w", f.Name, res)
}
