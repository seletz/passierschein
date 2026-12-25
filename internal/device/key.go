package device

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/seletz/passierschein/internal/token"
	"github.com/seletz/passierschein/internal/tokenfile"
)

// KeyStore keeps the private key with which the daemon signs (G68). Token
// returns an error of the kind [token.ErrNotFound] if the store is empty.
type KeyStore interface {
	Token() (token.Token, error)
	Put(t token.Token, replace bool) error
}

// FileKeyStore keeps the key in a file with the mode 0600. Only the fake
// backend uses it: with a real backend, the key is in the keychain.
type FileKeyStore struct{ Path string }

// Token reads the file.
func (f FileKeyStore) Token() (token.Token, error) {
	if _, err := os.Lstat(f.Path); errors.Is(err, fs.ErrNotExist) {
		return token.Token{}, token.ErrNotFound
	}
	return tokenfile.Read(f.Path)
}

// Put writes a new file. It never replaces a file.
func (f FileKeyStore) Put(t token.Token, _ bool) error {
	if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(f.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(t.Reveal() + "\n")
	return errors.Join(err, file.Sync(), file.Close())
}

// LoadKey returns the signing key of the store. It makes a new key only for
// an empty store. A key that cannot be read is an error: with a new key,
// each device needs a new enrolment, and only the human decides that. No
// error holds a part of the key.
func LoadKey(s KeyStore) (*ecdsa.PrivateKey, error) {
	t, err := s.Token()
	if errors.Is(err, token.ErrNotFound) {
		return newKeyIn(s)
	}
	if err != nil {
		return nil, fmt.Errorf("device: cannot read the signing key: %w", err)
	}
	der, err := base64.StdEncoding.DecodeString(t.Reveal())
	if err != nil {
		return nil, errors.New("device: the stored signing key is not valid")
	}
	k, err := x509.ParsePKCS8PrivateKey(der)
	key, ok := k.(*ecdsa.PrivateKey)
	if err != nil || !ok || key.Curve != elliptic.P256() {
		return nil, errors.New("device: the stored signing key is not valid")
	}
	return key, nil
}

func newKeyIn(s KeyStore) (*ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	if err := s.Put(token.New(base64.StdEncoding.EncodeToString(der)), false); err != nil {
		return nil, fmt.Errorf("device: cannot store the signing key: %w", err)
	}
	return key, nil
}
