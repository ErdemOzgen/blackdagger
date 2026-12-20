package management

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestW06OfflineStaging(t *testing.T) {
	a, _ := testApp(t)
	prior, _ := load(a.Dir)
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	must(t, e == nil)
	file := func(name string, b []byte) string {
		p := filepath.Join(a.Dir, name)
		must(t, os.WriteFile(p, b, 0600) == nil)
		return p
	}
	file("trusted-update.pub", []byte(base64.StdEncoding.EncodeToString(pub)))
	good := []byte("synthetic signed package")
	signature := file("signature", ed25519.Sign(priv, good))
	must(t, StageUpdate(a.Dir, file("new", good), signature) == nil)
	must(t, StageUpdate(a.Dir, file("altered", []byte("changed")), signature) != nil)
	data, e := os.ReadFile(filepath.Join(a.Dir, "candidate.pending"))
	must(t, e == nil && string(data) == string(good))
	next, e := load(a.Dir)
	must(t, e == nil && reflect.DeepEqual(prior, next))
}
