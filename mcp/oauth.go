package mcp

// OAuth 2.1 for MCP clients: authorization code with PKCE, and dynamic client registration.
// Honeydew is both the authorization server and the resource.

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

const maxBody = 1 << 20

func address(ctx context.Context) string {
	return strings.TrimSuffix(urls.To(ctx, "/"), "/")
}

// Resource is the protected resource metadata (RFC 9728).
func Resource(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"resource":                 address(r) + "/mcp",
		"authorization_servers":    []string{address(r)},
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "Honeydew 2",
	})
}

// Server is the authorization server metadata (RFC 8414).
func Server(r *web.Request) *web.Response {
	base := address(r)

	return web.JSON(map[string]any{
		"issuer":                                base,
		"authorization_endpoint":                base + "/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"registration_endpoint":                 base + "/oauth/register",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none"},
	})
}

func refuse(code, description string) *web.Response {
	return web.JSON(map[string]any{"error": code, "error_description": description}).WithStatus(http.StatusBadRequest)
}

// Register is dynamic client registration (RFC 7591), for public clients that prove themselves
// with PKCE. A registered client can do nothing until a member approves it.
func Register(r *web.Request) *web.Response {
	var wanted struct {
		Name         string   `json:"client_name"`
		RedirectURIs []string `json:"redirect_uris"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil || json.Unmarshal(body, &wanted) != nil {
		return refuse("invalid_client_metadata", "Send JSON.")
	}
	if len(wanted.RedirectURIs) == 0 || len(wanted.RedirectURIs) > 20 || !allAcceptable(wanted.RedirectURIs) {
		return refuse("invalid_redirect_uri", "Redirect URIs must use HTTPS, or HTTP on this computer.")
	}

	name := []rune(strings.TrimSpace(wanted.Name))
	if len(name) == 0 {
		name = []rune("An app")
	}
	client := Client{ClientID: "hdc_" + str.Random(32), Name: string(name[:min(len(name), 100)]), RedirectURIs: db.NewJSON(wanted.RedirectURIs)}
	if err := model.Create(r, &client); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"client_id": client.ClientID, "client_id_issued_at": client.CreatedAt.Unix(), "client_name": client.Name,
		"redirect_uris": wanted.RedirectURIs, "token_endpoint_auth_method": "none",
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"},
	}).WithStatus(http.StatusCreated)
}

func allAcceptable(uris []string) bool {
	for _, uri := range uris {
		parsed, err := url.Parse(uri)
		if err != nil || strings.Contains(uri, "#") || parsed.Hostname() == "" {
			return false
		}
		local := slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, parsed.Hostname())
		if parsed.Scheme != "https" && (parsed.Scheme != "http" || !local) {
			return false
		}
	}

	return true
}

// Request is what a client asks for when it sends the member to approve it.
type Request struct {
	ResponseType string `json:"response_type"`
	ClientID     string `json:"client_id"`
	RedirectURI  string `json:"redirect_uri"`
	State        string `json:"state"`
	Challenge    string `json:"code_challenge"`
	Method       string `json:"code_challenge_method"`
}

// Create asks the member whether the app may act as them.
func Create(r *web.Request) *web.Response {
	request, err := r.Query[Request]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := known(r, request.ClientID, request.RedirectURI)
	if err != nil {
		return web.Fail(err)
	}
	if client == nil {
		return inertia.Render("Connect", inertia.Props{"app": nil})
	}
	if request.ResponseType != "code" || request.Challenge == "" || request.Method != "S256" {
		return web.Redirect(answer(request.RedirectURI, url.Values{"error": {"invalid_request"}, "state": {request.State}}))
	}

	back, _ := url.Parse(request.RedirectURI)

	return inertia.Render("Connect", inertia.Props{
		"app": client.Name, "host": back.Host, "request": map[string]string{
			"client_id": request.ClientID, "redirect_uri": request.RedirectURI, "state": request.State, "challenge": request.Challenge,
		},
	}).WithHeader("X-Frame-Options", "DENY").WithHeader("Content-Security-Policy", "frame-ancestors 'none'")
}

type Decision struct {
	ClientID    string `json:"client_id"`
	RedirectURI string `json:"redirect_uri"`
	State       string `json:"state"`
	Challenge   string `json:"challenge"`
	Approve     bool   `json:"approve"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClientID, rule.Required),
		rule.Field(&f.RedirectURI, rule.Required),
		rule.Field(&f.Challenge, rule.Required, rule.Max(200)),
	)
}

// Store sends the browser back to the app with a code, or a refusal.
func Store(r *web.Request) *web.Response {
	decision, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := known(r, decision.ClientID, decision.RedirectURI)
	if err != nil {
		return web.Fail(err)
	}
	if client == nil {
		return web.Abort(http.StatusBadRequest)
	}
	if !decision.Approve {
		return inertia.Location(answer(decision.RedirectURI, url.Values{"error": {"access_denied"}, "state": {decision.State}}))
	}

	secret := str.Random(48)
	err = model.Create(r, &Code{
		CodeHash: hash(secret), ClientID: client.ClientID, UserID: models.CurrentUser(r).ID,
		RedirectURI: decision.RedirectURI, Challenge: decision.Challenge, ExpiresAt: date.Now(r).Add(10 * time.Minute),
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Location(answer(decision.RedirectURI, url.Values{"code": {secret}, "state": {decision.State}}))
}

// known returns the client if it registered the redirect URI, or nil. Nothing is sent to an
// address that isn't registered.
func known(ctx context.Context, clientID, redirectURI string) (*Client, error) {
	client, err := model.Query[Client]().WhereEq("client_id", clientID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil || !slices.Contains(client.RedirectURIs.V, redirectURI) {
		return nil, err
	}

	return &client, nil
}

func answer(redirectURI string, values url.Values) string {
	parsed, _ := url.Parse(redirectURI)
	query := parsed.Query()
	for name, value := range values {
		if value[0] != "" {
			query.Set(name, value[0])
		}
	}
	parsed.RawQuery = query.Encode()

	return parsed.String()
}

var errInvalidGrant = errors.New("mcp: invalid grant")

// Exchange trades a code or a refresh token for tokens. Each works once: it's deleted as it's
// traded, and only the request that deleted it gets tokens.
func Exchange(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		return refuse("invalid_request", "Send a form.")
	}

	access, refresh := "hda_"+str.Random(48), "hdr_"+str.Random(48)
	err = db.Transaction(r, func(ctx context.Context) error {
		var userID int64
		var name string
		switch form.Get("grant_type") {
		case "authorization_code":
			userID, name, err = spendCode(ctx, form)
		case "refresh_token":
			userID, name, err = spendRefresh(ctx, form)
		default:
			return errInvalidGrant
		}
		if err != nil {
			return err
		}

		now, refreshHash, clientID := date.Now(ctx), hash(refresh), form.Get("client_id")

		return model.Create(ctx, &Token{
			UserID: userID, Name: name, ClientID: &clientID, TokenHash: hash(access), RefreshHash: &refreshHash,
			ExpiresAt: new(now.Add(accessTTL)), RefreshExpiresAt: new(now.Add(refreshTTL)), UsedAt: &now,
		})
	})
	if errors.Is(err, errInvalidGrant) {
		return refuse("invalid_grant", "That code or refresh token isn't valid.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"access_token": access, "token_type": "Bearer", "expires_in": int(accessTTL / time.Second), "refresh_token": refresh,
	}).WithHeader("Cache-Control", "no-store")
}

func spendCode(ctx context.Context, form url.Values) (int64, string, error) {
	code, err := model.Query[Code]().WhereEq("code_hash", hash(form.Get("code"))).First(ctx)
	if db.IsNotFound(err) {
		return 0, "", errInvalidGrant
	}
	if err != nil {
		return 0, "", err
	}
	if !code.ExpiresAt.After(date.Now(ctx)) || code.ClientID != form.Get("client_id") ||
		code.RedirectURI != form.Get("redirect_uri") || !proves(form.Get("code_verifier"), code.Challenge) {
		return 0, "", errInvalidGrant
	}
	client, err := known(ctx, code.ClientID, code.RedirectURI)
	if err != nil {
		return 0, "", err
	}
	if client == nil {
		return 0, "", errInvalidGrant
	}

	return code.UserID, client.Name, spend(model.Query[Code]().WhereEq("id", code.ID).Delete(ctx))
}

func spendRefresh(ctx context.Context, form url.Values) (int64, string, error) {
	token, err := model.Query[Token]().WhereEq("refresh_hash", hash(form.Get("refresh_token"))).First(ctx)
	if db.IsNotFound(err) {
		return 0, "", errInvalidGrant
	}
	if err != nil {
		return 0, "", err
	}
	if !token.RefreshExpiresAt.After(date.Now(ctx)) || *token.ClientID != form.Get("client_id") {
		return 0, "", errInvalidGrant
	}

	return token.UserID, token.Name, spend(model.Query[Token]().WhereEq("id", token.ID).Delete(ctx))
}

func spend(deleted int64, err error) error {
	if err == nil && deleted == 0 {
		return errInvalidGrant
	}

	return err
}

type NewToken struct {
	Name string `json:"name"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

// StoreToken makes a personal token and shows it once.
func StoreToken(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}
	secret, err := Personal(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "token", secret)

	return web.Back()
}

// DestroyToken disconnects an app or deletes a personal token.
func DestroyToken(r *web.Request) *web.Response {
	token, err := model.Query[Token]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "token")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
