package controllers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podcastapp/api/config"
	"podcastapp/api/feeds"
	"podcastapp/api/internal/testdb"
	"podcastapp/api/models"
	"podcastapp/api/security"
)

const password = "correct horse"

type app struct {
	*testing.T
	cfg    config.Config
	db     *gorm.DB
	router http.Handler
}

func newApp(t *testing.T, change func(*config.Config)) *app {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{PublicURL: "https://pods.example.com", WebOrigin: "https://web.example.com"}
	if change != nil {
		change(&cfg)
	}
	db := testdb.Open(t)
	router, err := NewRouter(cfg, db, feeds.NewService(db, time.Hour, true))
	if err != nil {
		t.Fatal(err)
	}
	return &app{T: t, cfg: cfg, db: db, router: router}
}

func (a *app) request(method, path, token string, body any, want int, headers ...string) (*httptest.ResponseRecorder, map[string]any) {
	a.Helper()
	var payload string
	if s, ok := body.(string); ok {
		payload = s
	} else if body != nil {
		bytes, _ := json.Marshal(body)
		payload = string(bytes)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res := httptest.NewRecorder()
	a.router.ServeHTTP(res, req)
	if res.Code != want {
		a.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
	}
	var data map[string]any
	json.Unmarshal(res.Body.Bytes(), &data)
	return res, data
}

func (a *app) link(kind string) string {
	a.Helper()
	url, err := security.CreateLink(a.db, a.cfg.PublicURL, kind, nil, time.Hour)
	if err != nil {
		a.Fatal(err)
	}
	return tokenFrom(url)
}

func (a *app) signUp(kind, username string) string {
	a.Helper()
	_, data := a.request("POST", "/auth/sign-up", "", gin.H{
		"token": a.link(kind), "username": username, "password": password, "use_token": true}, 201)
	return data["token"].(string)
}

func (a *app) signIn(username, password string, want int) string {
	a.Helper()
	_, data := a.request("POST", "/auth/sign-in", "", gin.H{"login": username, "password": password, "use_token": true}, want)
	token, _ := data["token"].(string)
	return token
}

func tokenFrom(url string) string {
	_, token, _ := strings.Cut(url, "#token=")
	return token
}

func feedServer(t *testing.T, episodes int) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Show</title>`)
		for i := range episodes {
			// Pairs share a date, to check that paging doesn't skip any.
			fmt.Fprintf(w, `<item><title>%d</title><guid>%d</guid><pubDate>Tue, %02d Dec 2026 10:00:00 GMT</pubDate>`+
				`<enclosure url="https://example.com/%d.mp3?secret=1" type="audio/mpeg"/></item>`, i, i, i/2+1, i)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestSignUpNeedsAnUnusedLink(t *testing.T) {
	a := newApp(t, nil)
	spareSetup := a.link(models.LinkSetup)
	admin := a.signUp(models.LinkSetup, "Scott")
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

	res, data := a.request("POST", "/auth/sign-in", "", gin.H{"login": "SCOTT", "password": password}, 200)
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
	if session.TokenHash == phone {
		t.Error("token was stored in plain text")
	}
	a.request("DELETE", "/sessions/"+session.SessionID, stranger, nil, 404)
	a.db.Model(&session).Update("expires_at", time.Now().UTC().Add(-time.Second))
	a.request("GET", "/users/me", phone, nil, 401)
}

func TestAdminPasswordReset(t *testing.T) {
	a := newApp(t, nil)
	admin := a.signUp(models.LinkSetup, "admin")
	friend := a.signUp(models.LinkInvite, "friend")
	_, me := a.request("GET", "/users/me", friend, nil, 200)

	resetLink := func() string {
		_, data := a.request("POST", "/users/"+me["user_id"].(string)+"/reset-link", admin, nil, 201)
		return tokenFrom(data["url"].(string))
	}
	first, second := resetLink(), resetLink()
	a.request("POST", "/auth/sign-up", "", gin.H{"token": first, "username": "sneaky", "password": password}, 403)
	a.request("POST", "/auth/reset-password/confirm", "", gin.H{"token": first, "password": "new password"}, 204)
	a.request("POST", "/auth/reset-password/confirm", "", gin.H{"token": first, "password": "new password"}, 403)
	a.request("POST", "/auth/reset-password/confirm", "", gin.H{"token": second, "password": "new password"}, 403)

	a.request("GET", "/users/me", friend, nil, 401) // Signed out everywhere
	a.request("GET", "/users/me", admin, nil, 200)
	a.signIn("friend", password, 401)
	a.signIn("friend", "new password", 200)
	a.request("POST", "/auth/reset-password", "", gin.H{"login": "friend"}, 501)
}

func TestEmailPasswordReset(t *testing.T) {
	host, port, messages := smtpServer(t)
	a := newApp(t, func(cfg *config.Config) {
		cfg.SMTP = config.SMTP{Host: host, Port: port, From: "Podcasts <pods@example.com>"}
	})
	token := a.signUp(models.LinkInvite, "scott")
	a.request("PUT", "/users/me/email", token, gin.H{"email": "me@example.com", "current_password": "wrong"}, 403)
	a.request("PUT", "/users/me/email", token, gin.H{"email": "a@b.c\r\nBcc: x@y.z", "current_password": password}, 422)
	a.request("PUT", "/users/me/email", token, gin.H{"email": "Me@Example.com", "current_password": password}, 200)

	a.request("POST", "/auth/reset-password", "", gin.H{"login": "nobody"}, 204)
	a.request("POST", "/auth/reset-password", "", gin.H{"login": "me@example.com"}, 204)
	var message string
	select {
	case message = <-messages:
	case <-time.After(5 * time.Second):
		t.Fatal("no email was sent")
	}
	match := regexp.MustCompile(`https://pods\.example\.com/reset-password#token=(\S+)`).FindStringSubmatch(message)
	if match == nil || !strings.Contains(message, "To: <me@example.com>") {
		t.Fatalf("unexpected email: %s", message)
	}
	a.request("POST", "/auth/reset-password/confirm", "", gin.H{"token": match[1], "password": "new password"}, 204)
	a.signIn("me@example.com", "new password", 200)
}

func TestChangePasswordKeepsThisDevice(t *testing.T) {
	a := newApp(t, nil)
	this := a.signUp(models.LinkInvite, "scott")
	other := a.signIn("scott", password, 200)
	a.request("PUT", "/users/me/password", this, gin.H{"current_password": "wrong", "new_password": "new password"}, 403)
	a.request("PUT", "/users/me/password", this, gin.H{"current_password": password, "new_password": "new password"}, 204)
	a.request("GET", "/users/me", this, nil, 200)
	a.request("GET", "/users/me", other, nil, 401)
}

func TestRateLimit(t *testing.T) {
	a := newApp(t, nil)
	for range 20 {
		a.signIn("scott", password, 401)
	}
	a.signIn("scott", password, 429)
}

func TestUsersOnlySeeTheirOwnPodcasts(t *testing.T) {
	a := newApp(t, nil)
	private := feedServer(t, 3).URL + "/?token=secret"
	owner := a.signUp(models.LinkInvite, "owner")
	other := a.signUp(models.LinkInvite, "other")
	_, podcast := a.request("POST", "/subscriptions", owner, gin.H{"rss": private}, 201)
	podcastID := podcast["podcast_id"].(string)
	var episode models.Episode
	a.db.First(&episode)

	a.request("GET", "/subscriptions/"+podcastID, owner, nil, 200)
	a.request("GET", "/episodes/"+episode.EpisodeID, owner, nil, 200)

	a.request("GET", "/subscriptions/"+podcastID, other, nil, 404)
	a.request("DELETE", "/subscriptions/"+podcastID, other, nil, 404)
	a.request("GET", "/episodes/"+episode.EpisodeID, other, nil, 404)
	a.request("GET", "/episodes?cursor="+episode.EpisodeID, other, nil, 404)
	for _, path := range []string{"/subscriptions", "/episodes", "/episodes?podcast_id=" + podcastID} {
		if res, _ := a.request("GET", path, other, nil, 200); res.Body.String() != "[]" {
			t.Errorf("%s leaked: %s", path, res.Body)
		}
		a.request("GET", path, "", nil, 401)
	}

	a.request("DELETE", "/subscriptions/"+podcastID, owner, nil, 204)
	a.request("GET", "/episodes/"+episode.EpisodeID, owner, nil, 404)
}

func TestEpisodePaging(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(t, 11).URL}, 201)
	for _, sort := range []string{"asc", "desc"} {
		var all []models.Episode
		cursor := ""
		for range 10 {
			res, _ := a.request("GET", "/episodes?limit=3&sort="+sort+"&cursor="+cursor, token, nil, 200)
			var page []models.Episode
			json.Unmarshal(res.Body.Bytes(), &page)
			if len(page) == 0 {
				break
			}
			all = append(all, page...)
			cursor = page[len(page)-1].EpisodeID
		}
		seen := map[string]bool{}
		for i, episode := range all {
			seen[episode.EpisodeID] = true
			if i > 0 && all[i-1].PublishedAt.Compare(episode.PublishedAt) == map[string]int{"asc": 1, "desc": -1}[sort] {
				t.Errorf("%s: out of order at %d", sort, i)
			}
		}
		if len(all) != 11 || len(seen) != 11 {
			t.Errorf("%s: got %d episodes, %d unique, want 11", sort, len(all), len(seen))
		}
	}
	a.request("GET", "/episodes?limit=9999", token, nil, 422)
}

func TestInvalidFeedsAreRejected(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html></html>") }))
	defer page.Close()
	for _, rss := range []string{page.URL, "file:///etc/passwd", "nope", "http://127.0.0.1:1/"} {
		a.request("POST", "/subscriptions", token, gin.H{"rss": rss}, 422)
	}
	var count int64
	a.db.Model(&models.Podcast{}).Count(&count)
	if count != 0 {
		t.Errorf("%d invalid podcasts were saved", count)
	}
}

func TestImport(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	opml := `<opml><body><outline text="A" xmlUrl="https://example.com/a"/><outline text="B" xmlUrl="ftp://x"/></body></opml>`
	_, first := a.request("POST", "/subscriptions/import", token, opml, 200)
	_, second := a.request("POST", "/subscriptions/import", token, opml, 200)
	if first["added"] != 1.0 || first["invalid"] != 1.0 || second["added"] != 0.0 || second["already_subscribed"] != 1.0 {
		t.Errorf("got %v then %v", first, second)
	}
	a.request("POST", "/subscriptions/import", token, "nope", 422)
	a.request("POST", "/subscriptions/import", "", opml, 401)
}

// smtpServer accepts any email and passes on what it was sent.
func smtpServer(t *testing.T) (string, int, <-chan string) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	messages := make(chan string, 10)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			fmt.Fprint(conn, "220 test\r\n")
			scanner := bufio.NewScanner(conn)
			for scanner.Scan() {
				switch line := scanner.Text(); {
				case line == "DATA":
					fmt.Fprint(conn, "354 go\r\n")
					var message strings.Builder
					for scanner.Scan() && scanner.Text() != "." {
						message.WriteString(scanner.Text() + "\n")
					}
					messages <- message.String()
					fmt.Fprint(conn, "250 ok\r\n")
				case line == "QUIT":
					fmt.Fprint(conn, "221 bye\r\n")
					conn.Close()
				default:
					fmt.Fprint(conn, "250 ok\r\n")
				}
			}
		}
	}()
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	number, _ := strconv.Atoi(port)
	return host, number, messages
}

func TestCancelInvite(t *testing.T) {
	a := newApp(t, nil)
	admin := a.signUp(models.LinkSetup, "admin")
	friend := a.signUp(models.LinkInvite, "friend")
	_, data := a.request("POST", "/invites", admin, nil, 201)
	invite := tokenFrom(data["url"].(string))

	invites := func() []inviteResponse {
		res, _ := a.request("GET", "/invites", admin, nil, 200)
		var list []inviteResponse
		json.Unmarshal(res.Body.Bytes(), &list)
		return list
	}
	list := invites()
	if len(list) != 1 { // Used ones aren't listed
		t.Fatalf("got %d invites, want 1", len(list))
	}
	path := "/invites/" + list[0].InviteID
	a.request("GET", "/invites", friend, nil, 403)
	a.request("DELETE", path, friend, nil, 403)
	a.request("POST", "/auth/sign-up", "", gin.H{"token": list[0].InviteID, "username": "sneaky", "password": password}, 403)
	a.request("DELETE", path, admin, nil, 204)
	a.request("DELETE", path, admin, nil, 404)
	a.request("POST", "/auth/sign-up", "", gin.H{"token": invite, "username": "late", "password": password}, 403)
	if len(invites()) != 0 {
		t.Fatal("the canceled invite is still listed")
	}
}

func TestRemoveUser(t *testing.T) {
	a := newApp(t, nil)
	admin := a.signUp(models.LinkSetup, "admin")
	friend := a.signUp(models.LinkInvite, "friend")
	a.request("POST", "/subscriptions", friend, gin.H{"rss": feedServer(t, 1).URL}, 201)
	id := func(token string) string {
		_, me := a.request("GET", "/users/me", token, nil, 200)
		return me["user_id"].(string)
	}
	friendID, adminID := id(friend), id(admin)

	a.request("DELETE", "/users/"+adminID, friend, nil, 403)
	a.request("DELETE", "/users/"+adminID, admin, nil, 403) // Would leave no admin
	a.request("DELETE", "/users/"+friendID, admin, nil, 204)
	a.request("DELETE", "/users/"+friendID, admin, nil, 404)
	a.request("GET", "/users/me", friend, nil, 401)
	a.signIn("friend", password, 401)

	var count int64
	a.db.Model(&models.Subscription{}).Where("user_id = ?", friendID).Count(&count)
	if count != 0 {
		t.Fatal("their subscriptions are still there")
	}
	a.signUp(models.LinkInvite, "friend") // The name is free again
}

func TestChangingEmailCancelsResetLinks(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	_, me := a.request("GET", "/users/me", token, nil, 200)
	userID := me["user_id"].(string)
	url, err := security.CreateLink(a.db, a.cfg.PublicURL, models.LinkReset, &userID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	a.request("PUT", "/users/me/email", token, gin.H{"email": "new@example.com", "current_password": password}, 200)
	a.request("POST", "/auth/reset-password/confirm", "", gin.H{"token": tokenFrom(url), "password": "new password"}, 403)
}
