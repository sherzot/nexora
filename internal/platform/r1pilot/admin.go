package r1pilot

import (
	"context"
	"encoding/json"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/localpeer"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// InitializeAdmin creates only a new local custody root. It never enables SQL
// grants, source records, a session, or dispatch. Missing stores never auto-init.
func InitializeAdmin(ctx context.Context, s Settings) error {
	if _, err := localAdminAccount(s); err != nil {
		return err
	}
	if !s.admin {
		return ErrSettings
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return InitializeState(s.StateRoot)
}
func OpenAdmin(ctx context.Context, s Settings, generation string) (string, error) {
	if !s.admin || !validToken(generation) {
		return "", ErrSettings
	}
	account, err := localAdminAccount(s)
	if err != nil {
		return "", err
	}
	id, err := storeID(s.StateRoot)
	if err != nil || !validToken(id) {
		return "", inference.ErrContinuity
	}
	// The live dispatcher owns the flock; the admin reads only immutable identity.
	// SQL binds the exact generation/store and single-use decision authoritatively.
	names, err := os.ReadDir(s.StateRoot)
	if err != nil {
		return "", inference.ErrContinuity
	}
	decisions := 0
	for _, entry := range names {
		if strings.HasPrefix(entry.Name(), "decision-") {
			decisions++
		}
	}
	if decisions >= 64 {
		return "", inference.ErrCapacity
	}
	decision, err := entropy(32)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(struct {
		Store, Generation, Decision string
		UID, GID                    uint32
	}{id, generation, decision, account.UID, account.GID})
	if err != nil {
		return "", err
	}
	if err = exclusive(filepath.Join(s.StateRoot, "decision-"+decision), body); err != nil {
		return "", inference.ErrUnknown
	}
	initArgs := append(accountArgs(account), bytesArg(id), bytesArg(generation))
	if _, err = transact(ctx, s, `SELECT r1_runtime.initialize($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea)::text`, initArgs); err != nil {
		return "", err
	}
	args := append(accountArgs(account), bytesArg(id), bytesArg(generation), bytesArg(decision))
	b, err := transact(ctx, s, `SELECT r1_runtime.open_session($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6::bytea)::text`, args)
	if err != nil {
		return "", err
	}
	var result map[string]json.RawMessage
	if json.Unmarshal(b, &result) != nil {
		return "", inference.ErrUnknown
	}
	return decision, nil
}

// The command's kernel peer is observed on a fresh private socket, not inferred
// from owner configuration. This is OS-account provenance, not human attestation.
func localAdminAccount(s Settings) (Account, error) {
	if !s.admin || privateDirectory(s.SocketRoot) != nil {
		return Account{}, ErrSettings
	}
	suffix, err := entropy(8)
	if err != nil {
		return Account{}, err
	}
	path := filepath.Join(s.SocketRoot, "a-"+suffix+".sock")
	if len(path) > 103 {
		return Account{}, ErrSettings
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return Account{}, err
	}
	l.SetUnlinkOnClose(false)
	defer l.Close()
	if err = os.Chmod(path, 0600); err != nil {
		return Account{}, err
	}
	client, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return Account{}, err
	}
	defer client.Close()
	server, err := l.AcceptUnix()
	if err != nil {
		return Account{}, err
	}
	defer server.Close()
	peer, err := localpeer.Read(server)
	if err != nil || peer.UID != s.UID || peer.GID != s.GID {
		return Account{}, inference.ErrDenied
	}
	return Account{peer.UID, peer.GID}, nil
}
