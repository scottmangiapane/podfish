package controllers

import (
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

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
