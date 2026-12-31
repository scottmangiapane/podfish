package controllers

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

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
