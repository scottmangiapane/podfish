package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
	"podfish/api/security"
)

func TestSignUpNeedsAnUnusedLink(t *testing.T) {
	a := newApp(t, nil)
	spareSetup := a.link(models.LinkSetup)
	if _, setup := a.request("GET", "/auth/setup", "", nil, 200); setup["needs_setup"] != true {
		t.Errorf("got %v before the first account", setup)
	}
	admin := a.signUp(models.LinkSetup, "Scott")
	if _, setup := a.request("GET", "/auth/setup", "", nil, 200); setup["needs_setup"] != false {
		t.Errorf("got %v after the first account", setup)
	}
	_, me := a.request("GET", "/users/me", admin, nil, 200)
	if me["username"] != "scott" || me["is_admin"] != true {
		t.Errorf("unexpected user: %v", me)
	}
	body := func(token, username string) gin.H {
		return gin.H{"token": token, "username": username, "password": password}
	}
	a.request("POST", "/auth/sign-up", "", body(spareSetup, "intruder"), 403)
	a.request("POST", "/auth/sign-up", "", body("guess", "intruder"), 403)

	_, invite := a.request("POST", "/invites", admin, nil, 201)
	token := tokenFrom(invite["url"].(string))
	a.request("POST", "/auth/sign-up", "", body(token, "scott"), 409) // Doesn't use up the link
	a.request("POST", "/auth/sign-up", "", body(token, "a b"), 422)
	a.request("POST", "/auth/sign-up", "", body(token, "friend"), 201)
	a.request("POST", "/auth/sign-up", "", body(token, "another"), 403)

	friend := a.signIn("friend", password, 200)
	a.request("POST", "/invites", friend, nil, 403)
	a.request("GET", "/users", friend, nil, 403)
	a.request("POST", "/users/"+me["user_id"].(string)+"/reset-link", friend, nil, 403)
}

func TestInviteCannotBeUsedTwiceAtOnce(t *testing.T) {
	a := newApp(t, nil)
	token := a.link(models.LinkInvite)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			body := fmt.Sprintf(`{"token":%q,"username":"user%d","password":%q}`, token, i, password)
			a.router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/v1/auth/sign-up", strings.NewReader(body)))
		})
	}
	wg.Wait()
	var count int64
	a.db.Model(&models.User{}).Count(&count)
	if count != 1 {
		t.Errorf("one invite created %d accounts", count)
	}
}

func TestSessions(t *testing.T) {
	a := newApp(t, nil)
	phone := a.signUp(models.LinkInvite, "scott")
	a.signIn("scott", "wrong password", 401)
	a.signIn("nobody", password, 401)

	res, data := a.request("POST", "/auth/sign-in", "", gin.H{"username": "SCOTT", "password": password}, 200)
	cookie := res.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || data["token"] != nil {
		t.Errorf("unexpected cookie: %v", cookie)
	}
	web := cookie.Name + "=" + cookie.Value
	a.request("GET", "/users/me", "", nil, 200, "Cookie", web)

	// Other websites can't use the cookie, but the web app can.
	a.request("POST", "/auth/sign-out", "", nil, 403, "Cookie", web, "Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site")
	res, _ = a.request("GET", "/users/me", "", nil, 200, "Cookie", web, "Origin", "https://evil.example")
	if res.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("another website can read responses")
	}
	a.request("POST", "/auth/sign-out", "", nil, 204, "Cookie", web, "Origin", a.cfg.WebOrigin, "Sec-Fetch-Site", "cross-site")
	a.request("GET", "/users/me", "", nil, 401, "Cookie", web)

	stranger := a.signUp(models.LinkInvite, "stranger")
	var session models.Session
	a.db.First(&session, "token_hash = ?", security.HashToken(phone))
	a.signIn("scott", password, 200)
	res, _ = a.request("GET", "/sessions", phone, nil, 200)
	var devices []models.Session
	if err := json.Unmarshal(res.Body.Bytes(), &devices); err != nil || len(devices) != 2 {
		t.Fatalf("unexpected devices: %v, %v", devices, err)
	}
	for _, device := range devices {
		if device.IsCurrent != (device.SessionID == session.SessionID) {
			t.Errorf("wrong device marked as current: %v", device)
		}
	}
	if session.TokenHash == phone {
		t.Error("token was stored in plain text")
	}
	a.request("DELETE", "/sessions/"+session.SessionID, stranger, nil, 404)
	a.db.Model(&session).Update("expires_at", time.Now().UTC().Add(-time.Second))
	a.request("GET", "/users/me", phone, nil, 401)
}

func TestRateLimit(t *testing.T) {
	a := newApp(t, nil)
	for range 20 {
		a.signIn("scott", password, 401)
	}
	a.signIn("scott", password, 429)
}
