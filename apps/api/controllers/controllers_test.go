package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/config"
	"podfish/api/covers"
	"podfish/api/directory"
	"podfish/api/feeds"
	"podfish/api/httpclient"
	"podfish/api/internal/testdb"
	"podfish/api/library"
	"podfish/api/models"
	"podfish/api/security"
)

const password = "correct horse"

type app struct {
	*testing.T
	cfg     config.Config
	db      *gorm.DB
	library *library.Library
	router  http.Handler
}

func newApp(t *testing.T, change func(*config.Config)) *app {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{PublicURL: "https://pods.example.com", WebOrigin: "https://web.example.com"}
	if change != nil {
		change(&cfg)
	}
	db := testdb.Open(t)
	client := httpclient.New(netip.MustParsePrefix("127.0.0.0/8"))
	store, err := covers.NewStore(t.TempDir(), client)
	if err != nil {
		t.Fatal(err)
	}
	lib := library.New(db, t.TempDir(), client)
	router, err := NewRouter(cfg, db, directory.New(client, cfg.PodcastIndexURL, cfg.PodcastIndexKey, cfg.PodcastIndexSecret), feeds.NewService(db, time.Hour, client), store, lib)
	if err != nil {
		t.Fatal(err)
	}
	return &app{T: t, cfg: cfg, db: db, library: lib, router: router}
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
	_, data := a.request("POST", "/auth/sign-in", "", gin.H{"username": username, "password": password, "use_token": true}, want)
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
	a.request("POST", "/auth/reset-password", "", gin.H{"token": first, "password": "new password"}, 204)
	a.request("POST", "/auth/reset-password", "", gin.H{"token": first, "password": "new password"}, 403)
	a.request("POST", "/auth/reset-password", "", gin.H{"token": second, "password": "new password"}, 403)

	a.request("GET", "/users/me", friend, nil, 401) // Signed out everywhere
	a.request("GET", "/users/me", admin, nil, 200)
	a.signIn("friend", password, 401)
	a.signIn("friend", "new password", 200)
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
	a.db.Model(&episode).Update("description", "<p>Notes</p>")
	_, details := a.request("GET", "/episodes/"+episode.EpisodeID, owner, nil, 200)
	if details["description"] != "<p>Notes</p>" || details["podcast_title"] != podcast["title"] || details["audio_url"] != episode.AudioURL {
		t.Errorf("unexpected details: %v", details)
	}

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
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(t, 11).URL}, 201)
	if podcast["episode_count"] != 11.0 {
		t.Errorf("got a count of %v, want 11", podcast["episode_count"])
	}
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

func TestSearch(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	titles := []string{"Beyoncé, Part 1", "Beyoncé, Part 2", "ÉLAN: 100% true", "Something else"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Show</title>`)
		for i, title := range titles {
			fmt.Fprintf(w, `<item><title>%s</title><guid>%d</guid><pubDate>Tue, %02d Dec 2026 10:00:00 GMT</pubDate>`+
				`<enclosure url="https://example.com/%d.mp3"/></item>`, title, i, i+1, i)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	defer server.Close()
	a.request("POST", "/subscriptions", token, gin.H{"rss": server.URL}, 201)
	find := func(token, query string) (found []listedEpisode) {
		t.Helper()
		res, _ := a.request("GET", "/episodes?"+query, token, nil, 200)
		json.Unmarshal(res.Body.Bytes(), &found)
		return found
	}
	for search, want := range map[string][]string{
		"beyonce":      {titles[1], titles[0]},
		"2%20BEYONCE":  {titles[1]},
		"beyonce%20x":  {},
		"%C3%A9lan":    {titles[2]},
		"100%25":       {titles[2]},
		"_":            {}, // Isn't a wildcard.
		"%20":          {titles[3], titles[2], titles[1], titles[0]},
		"'%20OR%201=1": {},
	} {
		got := []string{}
		for _, episode := range find(token, "search="+search) {
			got = append(got, episode.Title)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", search, got, want)
		}
	}
	first := find(token, "search=part&limit=1")
	if len(first) != 1 || first[0].PodcastTitle != "Show" {
		t.Fatalf("got %+v", first)
	}
	second := find(token, "search=part&limit=1&cursor="+first[0].EpisodeID)
	if len(second) != 1 || second[0].Title != titles[0] {
		t.Errorf("got %+v on the next page", second)
	}
	if found := find(a.signUp(models.LinkInvite, "stranger"), "search=beyonce"); len(found) != 0 {
		t.Errorf("a stranger found %+v", found)
	}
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
