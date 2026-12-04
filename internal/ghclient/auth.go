package ghclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/depthmark/go-ghkit"
	"golang.org/x/sync/singleflight"
)

// installationTTL bounds how long an owner's installation, and the
// permissions it holds, are reused before GitHub is asked again. An org
// that accepts a newly requested permission is picked up within it.
const installationTTL = 15 * time.Minute

// AppAuth resolves the installation that owns an org and gets a token for
// it through go-ghkit, which signs the App JWT and caches each token
// (go/standards/github.md, github/2). It caches only the installations.
type AppAuth struct {
	app *ghkit.App
	now func() time.Time

	instMu    sync.RWMutex
	instCache map[string]*cachedInstallation

	sf singleflight.Group
}

type cachedInstallation struct {
	inst      ghkit.Installation
	fetchedAt time.Time
}

// NewAppAuth wraps app, which already holds the App ID, its signer and
// the API base URL.
func NewAppAuth(app *ghkit.App) *AppAuth {
	return &AppAuth{
		app:       app,
		now:       time.Now,
		instCache: map[string]*cachedInstallation{},
	}
}

// Installation resolves the installation that owns org, caching it for
// installationTTL. Concurrent lookups for the same org share one request.
func (a *AppAuth) Installation(ctx context.Context, org string) (ghkit.Installation, error) {
	a.instMu.RLock()
	if entry, ok := a.instCache[org]; ok && a.now().Sub(entry.fetchedAt) < installationTTL {
		inst := entry.inst
		a.instMu.RUnlock()
		return inst, nil
	}
	a.instMu.RUnlock()

	v, err, _ := a.sf.Do("inst:"+org, func() (any, error) {
		return a.app.OrgInstallation(ctx, org)
	})
	if err != nil {
		return ghkit.Installation{}, fmt.Errorf("resolving the installation for %q: %w", org, err)
	}
	inst := v.(ghkit.Installation)
	a.instMu.Lock()
	a.instCache[org] = &cachedInstallation{inst: inst, fetchedAt: a.now()}
	a.instMu.Unlock()
	return inst, nil
}

// Token returns an installation token for org. It asks for exactly the
// permissions the installation holds: go-ghkit refuses a token that names
// none, and asking for one an org has not accepted fails with 422. Narrowing
// per applier (github/3) is a later change.
func (a *AppAuth) Token(ctx context.Context, org string) (string, error) {
	inst, err := a.Installation(ctx, org)
	if err != nil {
		return "", err
	}
	tok, err := a.app.InstallationToken(ctx, inst.ID, ghkit.TokenRequest{Permissions: inst.Permissions})
	if err != nil {
		// The App was uninstalled or its permissions changed since the
		// lookup: look the installation up again on the next call.
		var apiErr *ghkit.APIError
		if errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusUnprocessableEntity) {
			a.instMu.Lock()
			delete(a.instCache, org)
			a.instMu.Unlock()
		}
		return "", fmt.Errorf("getting an installation token for %q: %w", org, err)
	}
	return tok.Value, nil
}
