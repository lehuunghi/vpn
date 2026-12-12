package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

var ErrInvite = errors.New("mã mời không hợp lệ, đã dùng hoặc hết hạn")

const tailcatSchema = `
CREATE TABLE IF NOT EXISTS tailcat_invites (
 token_hash BLOB PRIMARY KEY, platform TEXT NOT NULL,
 name TEXT NOT NULL, expires_at INTEGER NOT NULL, used INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tailcat_devices (
 node_key TEXT PRIMARY KEY, peer_id TEXT NOT NULL UNIQUE REFERENCES peers(id) ON DELETE CASCADE
);`

func (s *Store) NewTailcatInvite(ctx context.Context, platform, name string, ttl time.Duration) (string, time.Time, error) {
	if platform != "client" && platform != "android" && platform != "windows" {
		return "", time.Time{}, errors.New("loại mã mời không hợp lệ")
	}
	if name == "" || len(name) > 64 || ttl < time.Minute || ttl > 15*time.Minute {
		return "", time.Time{}, errors.New("tên hoặc thời hạn mã mời không hợp lệ")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))
	expires := time.Now().Add(ttl).Truncate(time.Second)
	_, err := s.db.ExecContext(ctx, `INSERT INTO tailcat_invites(token_hash,platform,name,expires_at) VALUES(?,?,?,?)`, hash[:], platform, name, expires.Unix())
	return token, expires, err
}

// ConsumeTailcatInvite burns the token atomically before peer creation. A failed
// registration requires a fresh invite, preventing concurrent double enrollment.
func (s *Store) ConsumeTailcatInvite(ctx context.Context, token, platform string) (string, error) {
	hash := sha256.Sum256([]byte(token))
	var name string
	err := s.db.QueryRowContext(ctx, `UPDATE tailcat_invites SET used=1 WHERE token_hash=? AND platform=? AND used=0 AND expires_at>? RETURNING name`, hash[:], platform, time.Now().Unix()).Scan(&name)
	if err == sql.ErrNoRows {
		err = ErrInvite
	}
	return name, err
}

func (s *Store) BindTailcatDevice(ctx context.Context, node, peer string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO tailcat_devices(node_key,peer_id) VALUES(?,?)`, node, peer)
	return err
}

func (s *Store) TailcatAllowed(ctx context.Context, node string) bool {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM tailcat_devices d JOIN peers p ON p.id=d.peer_id WHERE d.node_key=? AND p.enabled=1 AND (p.expires_at IS NULL OR p.expires_at>?)`, node, time.Now().Unix()).Scan(&n)
	return err == nil && n == 1
}

// TailcatPeerID resolves the authenticated identity once when a UDP flow is
// admitted. The engine then checks live peer state without SQL per packet.
func (s *Store) TailcatPeerID(ctx context.Context, node string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT peer_id FROM tailcat_devices WHERE node_key=?`, node).Scan(&id)
	return id, err
}
