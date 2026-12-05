package store

// A small Postgres client over the simple query protocol: TLS, SCRAM-SHA-256
// (or cleartext/trust) login, text results. It is all this store needs, so the
// bot carries no database driver.

import (
	"bytes"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type pgConn struct {
	mu   sync.Mutex
	dsn  *url.URL
	conn net.Conn
}

func newPGConn(dsn string) (*pgConn, error) {
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return nil, errors.New("store: bad Postgres connection string")
	}
	c := &pgConn{dsn: u}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *pgConn) close() {
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

func (c *pgConn) connect() error {
	c.close()
	host := c.dsn.Hostname()
	port := c.dsn.Port()
	if port == "" {
		port = "5432"
	}
	raw, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 15*time.Second)
	if err != nil {
		return err
	}
	raw.SetDeadline(time.Now().Add(30 * time.Second))
	mode := c.dsn.Query().Get("sslmode")
	conn := raw
	if mode != "disable" {
		if _, err := raw.Write([]byte{0, 0, 0, 8, 0x04, 0xd2, 0x16, 0x2f}); err != nil {
			raw.Close()
			return err
		}
		one := make([]byte, 1)
		if _, err := io.ReadFull(raw, one); err != nil {
			raw.Close()
			return err
		}
		if one[0] != 'S' {
			raw.Close()
			return errors.New("store: server refused TLS")
		}
		conn = tls.Client(raw, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		if err := conn.(*tls.Conn).Handshake(); err != nil {
			raw.Close()
			return err
		}
	}
	user := c.dsn.User.Username()
	pass, _ := c.dsn.User.Password()
	db := strings.TrimPrefix(c.dsn.Path, "/")
	if db == "" {
		db = user
	}
	var sm bytes.Buffer
	sm.Write([]byte{0, 3, 0, 0})
	for _, kv := range [][2]string{{"user", user}, {"database", db}, {"client_encoding", "UTF8"}, {"application_name", "grambot"}} {
		sm.WriteString(kv[0])
		sm.WriteByte(0)
		sm.WriteString(kv[1])
		sm.WriteByte(0)
	}
	sm.WriteByte(0)
	if err := writeRaw(conn, 0, sm.Bytes()); err != nil {
		conn.Close()
		return err
	}
	if err := c.auth(conn, user, pass); err != nil {
		conn.Close()
		return err
	}
	conn.SetDeadline(time.Time{})
	c.conn = conn
	return nil
}

// writeRaw writes one message: a type byte (0 for none), the length and body.
func writeRaw(w io.Writer, typ byte, body []byte) error {
	buf := make([]byte, 0, len(body)+5)
	if typ != 0 {
		buf = append(buf, typ)
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(body)+4))
	buf = append(buf, body...)
	_, err := w.Write(buf)
	return err
}

func readMsg(r io.Reader) (byte, []byte, error) {
	var h [5]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(h[1:])
	if n < 4 || n > 1<<30 {
		return 0, nil, errors.New("store: bad message length")
	}
	body := make([]byte, n-4)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, nil, err
	}
	return h[0], body, nil
}

// pgError formats an ErrorResponse body.
func pgError(body []byte) error {
	var sev, msg string
	for len(body) > 1 {
		code := body[0]
		end := bytes.IndexByte(body[1:], 0)
		if end < 0 {
			break
		}
		val := string(body[1 : 1+end])
		body = body[end+2:]
		switch code {
		case 'S':
			sev = val
		case 'M':
			msg = val
		}
	}
	return fmt.Errorf("postgres: %s: %s", sev, msg)
}

func (c *pgConn) auth(conn net.Conn, user, pass string) error {
	var sc *scram
	for {
		typ, body, err := readMsg(conn)
		if err != nil {
			return err
		}
		switch typ {
		case 'E':
			return pgError(body)
		case 'Z':
			return nil
		case 'R':
			if len(body) < 4 {
				return errors.New("store: short auth message")
			}
			switch binary.BigEndian.Uint32(body) {
			case 0: // ok
			case 3:
				if err := writeRaw(conn, 'p', append([]byte(pass), 0)); err != nil {
					return err
				}
			case 10:
				if !bytes.Contains(body[4:], []byte("SCRAM-SHA-256")) {
					return errors.New("store: server offers no SCRAM-SHA-256")
				}
				if sc, err = newScram(pass); err != nil {
					return err
				}
				first := sc.first()
				msg := append([]byte("SCRAM-SHA-256\x00"), 0, 0, 0, 0)
				binary.BigEndian.PutUint32(msg[14:], uint32(len(first)))
				msg = append(msg, first...)
				if err := writeRaw(conn, 'p', msg); err != nil {
					return err
				}
			case 11:
				if sc == nil {
					return errors.New("store: unexpected SASL step")
				}
				final, err := sc.next(string(body[4:]))
				if err != nil {
					return err
				}
				if err := writeRaw(conn, 'p', []byte(final)); err != nil {
					return err
				}
			case 12:
				if sc == nil || sc.verify(string(body[4:])) != nil {
					return errors.New("store: server signature mismatch")
				}
			default:
				return errors.New("store: unsupported Postgres auth method")
			}
		}
	}
}

// scram is the client side of SCRAM-SHA-256 (RFC 5802, 7677) without channel binding.
type scram struct {
	pass, nonce, bare, serverFirst string
	serverSig                      []byte
}

func newScram(pass string) (*scram, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	s := &scram{pass: pass, nonce: base64.StdEncoding.EncodeToString(b)}
	s.bare = "n=,r=" + s.nonce
	return s, nil
}

func (s *scram) first() string { return "n,," + s.bare }

func hmacSum(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

func (s *scram) next(serverFirst string) (string, error) {
	s.serverFirst = serverFirst
	var r, salt string
	iter := 0
	for _, p := range strings.Split(serverFirst, ",") {
		switch {
		case strings.HasPrefix(p, "r="):
			r = p[2:]
		case strings.HasPrefix(p, "s="):
			salt = p[2:]
		case strings.HasPrefix(p, "i="):
			iter, _ = strconv.Atoi(p[2:])
		}
	}
	if !strings.HasPrefix(r, s.nonce) || salt == "" || iter < 1 {
		return "", errors.New("store: bad SCRAM challenge")
	}
	sb, err := base64.StdEncoding.DecodeString(salt)
	if err != nil {
		return "", err
	}
	salted, err := pbkdf2.Key(sha256.New, s.pass, sb, iter, 32)
	if err != nil {
		return "", err
	}
	clientKey := hmacSum(salted, "Client Key")
	stored := sha256.Sum256(clientKey)
	withoutProof := "c=biws,r=" + r
	authMsg := s.bare + "," + serverFirst + "," + withoutProof
	sig := hmacSum(stored[:], authMsg)
	proof := make([]byte, len(clientKey))
	for i := range proof {
		proof[i] = clientKey[i] ^ sig[i]
	}
	s.serverSig = hmacSum(hmacSum(salted, "Server Key"), authMsg)
	return withoutProof + ",p=" + base64.StdEncoding.EncodeToString(proof), nil
}

func (s *scram) verify(final string) error {
	v := strings.TrimPrefix(final, "v=")
	got, err := base64.StdEncoding.DecodeString(v)
	if err != nil || subtle.ConstantTimeCompare(got, s.serverSig) != 1 {
		return errors.New("bad server signature")
	}
	return nil
}

// quote renders a string as a SQL literal (standard_conforming_strings is on).
func quote(s string) (string, error) {
	if strings.IndexByte(s, 0) >= 0 {
		return "", errors.New("store: NUL in text value")
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'", nil
}

func quoteBytes(b []byte) string { return "'\\x" + hex.EncodeToString(b) + "'::bytea" }

// query runs one statement and returns the text rows. It reconnects once when
// the connection was dropped (Neon suspends idle compute).
func (c *pgConn) query(sql string) ([][][]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if c.conn == nil {
			if err := c.connect(); err != nil {
				lastErr = err
				time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
				continue
			}
		}
		rows, err, retry := c.run(sql)
		if err == nil {
			return rows, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
		c.close()
	}
	return nil, lastErr
}

// run returns retry=true for transport errors, false for errors the server reported.
func (c *pgConn) run(sql string) (rows [][][]byte, err error, retry bool) {
	c.conn.SetDeadline(time.Now().Add(90 * time.Second))
	defer func() {
		if c.conn != nil {
			c.conn.SetDeadline(time.Time{})
		}
	}()
	if err := writeRaw(c.conn, 'Q', append([]byte(sql), 0)); err != nil {
		return nil, err, true
	}
	var serverErr error
	for {
		typ, body, err := readMsg(c.conn)
		if err != nil {
			return nil, err, true
		}
		switch typ {
		case 'D':
			n := int(binary.BigEndian.Uint16(body))
			row := make([][]byte, n)
			p := 2
			for i := 0; i < n; i++ {
				l := int32(binary.BigEndian.Uint32(body[p:]))
				p += 4
				if l >= 0 {
					row[i] = body[p : p+int(l)]
					p += int(l)
				}
			}
			rows = append(rows, row)
		case 'E':
			serverErr = pgError(body)
		case 'Z':
			if serverErr != nil {
				return nil, serverErr, false
			}
			return rows, nil, false
		}
	}
}
