// SPDX-License-Identifier: Elastic-2.0

package provideracceptance

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

const (
	providerDir   = "../.."
	clientID      = "client"
	clientSecret  = "secret"
	email         = "ada@example.com"
	duplicateName = "Used twice"
)

func TestProvider(t *testing.T) {
	if os.Getenv("RUN_PROVIDER_ACCEPTANCE") != "1" {
		t.Skip("use task check:provider-acceptance")
	}
	address := freeAddress(t)
	// The web app and the API have one address, as behind the proxy of an installation.
	api := "http://" + address
	issuer := startIssuer(t, api)
	startServer(t, address, map[string]string{"API_PUBLIC_URL": api, "API_APP_URL": api, "API_OIDC_ISSUER": issuer})
	p := signIn(t, api)
	p.createDuplicates(t)
	run(t, api, p.organization, p.token(t))
}

// freeAddress returns a loopback address that nothing listens on. The server needs the port in its
// public address, so it cannot choose one itself.
func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

func startIssuer(t *testing.T, api string) string {
	t.Helper()
	stub, err := New(Options{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURLs: []string{api + "/v1/oidc/sso/callback"},
		Claims: map[string]any{"sub": "ada", "email": email, "email_verified": true, "name": "Ada"},
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(stub.Handler())
	t.Cleanup(server.Close)
	stub.SetIssuer(server.URL)
	return server.URL
}

// startServer builds the server, migrates a new database and serves until the test ends.
const (
	apiImage      = "ghcr.io/ostendorf-cloud/alert-board-api:0.7.0@sha256:0075596097f6c2f2a637568afe2dd4042d050ff8460b36a87709d26a0c1b301b"
	postgresImage = "docker.io/library/postgres:18.7-alpine3.25@sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5"
)

func engine(ctx context.Context, env map[string]string, args ...string) error {
	name := os.Getenv("ENGINE")
	if name == "" {
		name = "docker"
	}
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // The developer selects the local container engine.
	cmd.Env = append(os.Environ(), list(env)...)
	return cmd.Run()
}

func cleanup(name string) func() {
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := engine(ctx, nil, "rm", "-fv", name); err != nil {
			fmt.Fprintln(os.Stderr, "remove", name, err)
		}
	}
}

func launch(t *testing.T, env map[string]string, image string, command ...string) {
	t.Helper()
	name := "acceptance-" + uuid.NewString()
	t.Cleanup(cleanup(name))
	args := []string{"run", "--name", name, "--network", "host"}
	if !slices.Contains(command, "migrate") {
		args = append(args, "-d")
	}
	for key := range env {
		args = append(args, "-e", key)
	}
	args = append(args, image)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	if err := engine(ctx, env, append(args, command...)...); err != nil {
		t.Fatalf("start %s %v: %v", image, command, err)
	}
}

func wait(ctx context.Context, ready func(context.Context) bool) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	for !ready(ctx) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return nil
}

func databaseEnv(address, user, password string) map[string]string {
	env := map[string]string{"API_DATABASE_URL": "postgres://" + user + ":" + password + "@" + address + "/alertboard?sslmode=disable"}
	if user == "alertboard" {
		env["API_DATABASE_RUNTIME_ROLE"] = "board_runtime"
	}
	return env
}

func startServer(t *testing.T, address string, extra map[string]string) {
	t.Helper()
	dbAddress := freeAddress(t)

	owner, runtime := rand.Text(), rand.Text()
	name := "db-" + uuid.NewString()
	t.Cleanup(cleanup(name))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	if err := engine(ctx, map[string]string{"POSTGRES_PASSWORD": owner}, "run", "--name", name, "-d", "-p", dbAddress+":5432", "-e", "POSTGRES_USER=alertboard", "-e", "POSTGRES_PASSWORD", postgresImage); err != nil {
		t.Fatalf("start PostgreSQL: %v", err)
	}
	if err := wait(ctx, func(c context.Context) bool {
		return engine(c, nil, "exec", name, "pg_isready", "-h", "127.0.0.1", "-U", "alertboard") == nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := engine(ctx, nil, "exec", name, "psql", "-U", "alertboard", "-c", "CREATE ROLE board_runtime LOGIN PASSWORD '"+runtime+"'"); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"API_LISTEN_ADDR": address, "API_METRICS_ADDR": "127.0.0.1:0", "API_SHUTDOWN_TIMEOUT": "5s",
		"API_OIDC_CLIENT_ID": clientID, "API_OIDC_CLIENT_SECRET": clientSecret,
		"API_ALLOWED_EMAILS": email, "API_SECRETS_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"API_TOTP_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
	}
	maps.Copy(env, extra)
	migrate := databaseEnv(dbAddress, "alertboard", owner)
	maps.Copy(migrate, env)
	launch(t, migrate, apiImage, "migrate")
	maps.Copy(env, databaseEnv(dbAddress, "board_runtime", runtime))
	launch(t, env, apiImage, "serve")
	if err := wait(ctx, func(c context.Context) bool {
		req, err := http.NewRequestWithContext(c, http.MethodGet, "http://"+address+"/readyz", nil)
		if err != nil {
			return false
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}); err != nil {
		t.Fatal(err)
	}
}

func list(env map[string]string) []string {
	out := []string{}
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}

// person is signed in like a browser.
type person struct {
	api          string
	client       *http.Client
	organization uuid.UUID
}

func signIn(t *testing.T, api string) *person {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &person{api: api, client: &http.Client{
		Jar: jar, Timeout: 30 * time.Second,
		CheckRedirect: func(r *http.Request, _ []*http.Request) error {
			// The provider part ends at a page of the web app, which does not run here.
			if r.URL.String() == api+"/account/return" {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}}
	var started struct {
		URL     string    `json:"authorization_url"`
		Attempt uuid.UUID `json:"attempt_id"`
	}
	p.send(t, http.MethodPost, "/v1/sessions/oidc/start", map[string]any{"provider": "sso", "redirect": true}, http.StatusOK, &started)
	p.visit(t, started.URL, api+"/account/return")
	p.send(t, http.MethodPost, "/v1/oidc/results", map[string]any{"attempt_id": started.Attempt}, http.StatusOK, nil)
	var me struct{ Organizations []struct{ ID uuid.UUID } }
	p.send(t, http.MethodGet, "/v1/me", nil, http.StatusOK, &me)
	if len(me.Organizations) == 0 {
		t.Fatal("the person has no organization")
	}
	p.organization = me.Organizations[0].ID
	return p
}

// visit opens the page of the provider, which sends the browser back to the API and then to landing.
func (p *person) visit(t *testing.T, page, landing string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, page, nil)
	if err != nil {
		t.Fatal("OIDC redirect request failed")
	}
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal("OIDC redirect request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get("Location"); resp.StatusCode != http.StatusSeeOther || got != landing {
		t.Fatalf("unexpected OIDC redirect (status %d)", resp.StatusCode)
	}
}

// csrf is the value of the cookie that every change repeats in a header.
func (p *person) csrf(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(p.api)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range p.client.Jar.Cookies(u) {
		if c.Name == "alert-board_csrf" {
			return c.Value
		}
	}
	return ""
}

func (p *person) send(t *testing.T, method, path string, body any, status int, out any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, p.api+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", p.api)
	req.Header.Set("X-CSRF-Token", p.csrf(t))
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	answer, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != status {
		t.Fatalf("%s %s = %d, want %d: %v", method, path, resp.StatusCode, status, err)
	}
	if out != nil {
		if err := json.Unmarshal(answer, out); err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
	}
}

func (p *person) path(collection string) string {
	return "/v1/organizations/" + p.organization.String() + "/" + collection
}

func (p *person) token(t *testing.T) string {
	t.Helper()
	var made struct{ Value string }
	p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Provider", "scope": "manage"}, http.StatusCreated, &made)
	if made.Value == "" {
		t.Fatal("empty token")
	}
	return made.Value
}

// createDuplicates makes two entries of each kind with one name, which a token cannot do.
func (p *person) createDuplicates(t *testing.T) {
	t.Helper()
	for collection, body := range map[string]map[string]any{
		"sources":    {"name": duplicateName, "kind": "alertmanager"},
		"heartbeats": {"name": duplicateName, "interval_seconds": 60, "grace_seconds": 0},
		"channels":   {"name": duplicateName, "chat_id": "-100", "language": "en-US", "bot_token": "123456:example"},
	} {
		for range 2 {
			p.send(t, http.MethodPost, p.path(collection), body, http.StatusCreated, nil)
		}
	}
}

// run starts the acceptance tests in the module of the provider. It fails when one is skipped or
// when none passed, because both would look like a success.
func run(t *testing.T, api string, organization uuid.UUID, token string) {
	t.Helper()
	tofu, err := exec.LookPath("tofu")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-json", "-run", "^TestAcc", "./internal/provider")
	cmd.Dir = providerDir
	cmd.Env = append(os.Environ(),
		"TF_ACC=1", "TF_ACC_TERRAFORM_PATH="+tofu,
		"TF_ACC_PROVIDER_HOST=registry.opentofu.org", "TF_ACC_PROVIDER_NAMESPACE=ostendorf-cloud",
		"ALERTBOARD_ENDPOINT="+api, "ALERTBOARD_TOKEN="+token, "ALERTBOARD_ORGANIZATION_ID="+organization.String(),
		"ALERTBOARD_TEST_DUPLICATE_NAME="+duplicateName,
	)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("provider tests: %v", err)
	}
	if err := validate(out); err != nil {
		t.Fatal(err)
	}
	t.Log("passed", expected)
}

var expected = []string{"TestAccLifecycle", "TestAccKindReplacesTheSource", "TestAccInvalidValues", "TestAccRotation", "TestAccRefusedRotation", "TestAccStateHoldsNoSecret", "TestAccConflicts", "TestAccDataSources"}

func validate(out []byte) error {
	passed := map[string]bool{}
	for line := range bytes.Lines(out) {
		var event struct{ Action, Test string }
		if err := json.Unmarshal(line, &event); err != nil {
			return err
		}
		switch event.Action {
		case "skip", "fail":
			return fmt.Errorf("%s: %s", event.Test, event.Action)
		case "pass":
			passed[event.Test] = true
		}
	}
	for _, name := range expected {
		if !passed[name] {
			return fmt.Errorf("missing %s", name)
		}
	}
	return nil
}
