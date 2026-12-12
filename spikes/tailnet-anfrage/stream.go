package tailnetspike

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"sync"
	"time"
)

// This file models option O3 over a byte relay: a TLS 1.3 channel between
// a38 mcp in the VM and the daemon, with pinned ed25519 keys on both sides.
// The relay (pa) forwards bytes and sees only TLS records.

// SelfCert makes a self-signed certificate for an ed25519 key.
func SelfCert(priv ed25519.PrivateKey) (tls.Certificate, error) {
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, priv.Public(), priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}, nil
}

func peerKey(cs tls.ConnectionState) (ed25519.PublicKey, error) {
	if len(cs.PeerCertificates) != 1 {
		return nil, errors.New("want exactly one peer certificate")
	}
	pub, ok := cs.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("peer key is not ed25519")
	}
	return pub, nil
}

// VMClientConfig pins the daemon key.
func VMClientConfig(vm ed25519.PrivateKey, daemonPub ed25519.PublicKey) (*tls.Config, error) {
	c, err := SelfCert(vm)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		MinVersion:         tls.VersionTLS13,
		Certificates:       []tls.Certificate{c},
		InsecureSkipVerify: true, // replaced by the pin below
		VerifyConnection: func(cs tls.ConnectionState) error {
			k, err := peerKey(cs)
			if err != nil {
				return err
			}
			if !k.Equal(daemonPub) {
				return errors.New("daemon key does not match the pin")
			}
			return nil
		},
	}, nil
}

// DaemonServerConfig requires a client key from the enrolment list.
func DaemonServerConfig(daemon ed25519.PrivateKey, enrolled map[string]EnrolledVM) (*tls.Config, error) {
	c, err := SelfCert(daemon)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{c},
		ClientAuth:   tls.RequireAnyClientCert,
		VerifyConnection: func(cs tls.ConnectionState) error {
			k, err := peerKey(cs)
			if err != nil {
				return err
			}
			if _, ok := enrolled[KeyID(k)]; !ok {
				return ErrUnknownKey
			}
			return nil
		},
	}, nil
}

// ServeStream runs the agent protocol over TLS on a connection from the
// relay. It returns the identity it used, or an error.
func ServeStream(d *Daemon, raw net.Conn, cfg *tls.Config, enrolled map[string]EnrolledVM) error {
	tc := tls.Server(raw, cfg)
	defer tc.Close()
	if err := tc.Handshake(); err != nil {
		return err
	}
	k, _ := peerKey(tc.ConnectionState())
	vm := enrolled[KeyID(k)]
	d.ServeConn(tc, Identity{World: vm.World, Project: vm.Project, Env: vm.Env, NodeID: "key:" + KeyID(k), VMName: vm.VMName, Way: "relay"})
	return nil
}

// RelayMode is what the relay tries.
type RelayMode int

// Relay modes.
const (
	RelayPassive RelayMode = iota // forward and record
	RelayFlip                     // flip one bit in the n-th byte from the VM after the handshake
)

// Relay forwards bytes between two connections and records what it sees.
type Relay struct {
	Mode    RelayMode
	FlipAt  int
	mu      sync.Mutex
	FromVM  bytes.Buffer
	ToVM    bytes.Buffer
	flipped bool
}

// Pipe forwards until one side closes.
func (r *Relay) Pipe(vm, daemon net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		buf := make([]byte, 32*1024)
		total := 0
		for {
			n, err := vm.Read(buf)
			if n > 0 {
				chunk := buf[:n]
				r.mu.Lock()
				r.FromVM.Write(chunk)
				if r.Mode == RelayFlip && !r.flipped && total+n > r.FlipAt {
					chunk[r.FlipAt-total] ^= 0x01
					r.flipped = true
				}
				r.mu.Unlock()
				total += n
				if _, werr := daemon.Write(chunk); werr != nil {
					break
				}
			}
			if err != nil {
				break
			}
		}
		closeWrite(daemon)
	}()
	go func() {
		defer wg.Done()
		w := io.MultiWriter(vm, lockedWriter{&r.mu, &r.ToVM})
		_, _ = io.Copy(w, daemon)
		closeWrite(vm)
	}()
	wg.Wait()
}

type lockedWriter struct {
	mu *sync.Mutex
	b  *bytes.Buffer
}

func (l lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func closeWrite(c net.Conn) {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
		return
	}
	_ = c.Close()
}

// RoundTrip sends one request on a client connection and reads one answer.
func RoundTrip(c io.ReadWriter, req Request) (Response, error) {
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return Response{}, err
	}
	var resp Response
	err := json.NewDecoder(c).Decode(&resp)
	return resp, err
}
