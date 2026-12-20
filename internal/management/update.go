package management

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"

	"github.com/ErdemOzgen/blackdagger/internal/atomicfile"
)

// StageUpdate is explicitly invoked offline. It cannot replace the running image.
// A trust anchor must be provisioned separately from both the package and workspace backup.
func StageUpdate(dir, packagePath, signaturePath string) error {
	key, e := bounded(filepath.Join(dir, "trusted-update.pub"))
	if e != nil {
		return errors.New("NO_TRUST_ANCHOR")
	}
	pub, e := base64.StdEncoding.DecodeString(string(key))
	if e != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("BAD_KEY")
	}
	sig, e := bounded(signaturePath)
	if e != nil {
		return e
	}
	info, e := os.Stat(packagePath)
	if e != nil || !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 128<<20 {
		return errors.New("INVALID_SIZE")
	}
	data, e := os.ReadFile(packagePath)
	if e != nil {
		return e
	}
	if !ed25519.Verify(pub, data, sig) {
		return errors.New("INVALID_SIGNATURE")
	}
	return atomicfile.Replace(filepath.Join(dir, "candidate.pending"), data)
}
