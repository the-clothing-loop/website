//go:build !ci

package integration_tests

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/the-clothing-loop/website/server/internal/controllers"
	"github.com/the-clothing-loop/website/server/internal/models"
	"github.com/the-clothing-loop/website/server/internal/tests/mocks"
	"github.com/the-clothing-loop/website/server/sharedtypes"
	"gorm.io/gorm"
)

func TestPauseAcrossLoops(t *testing.T) {
	a, _, host := mocks.MockChainAndUser(t, db, mocks.MockChainAndUserOptions{IsChainAdmin: true})
	b, _, otherHost := mocks.MockChainAndUser(t, db, mocks.MockChainAndUserOptions{IsChainAdmin: true})
	member, self := mocks.MockUser(t, db, a.ID, mocks.MockChainAndUserOptions{})
	_, peer := mocks.MockUser(t, db, a.ID, mocks.MockChainAndUserOptions{})
	_, root := mocks.MockUser(t, db, a.ID, mocks.MockChainAndUserOptions{IsRootAdmin: true})
	require.NoError(t, db.Create(&sharedtypes.UserChain{UserID: member.ID, ChainID: b.ID, IsApproved: true}).Error)

	update := func(token string, body gin.H, want int) {
		t.Helper()
		body["user_uid"] = member.UID
		c, result := mocks.MockGinContext(db, http.MethodPatch, "/v2/user", &body, token)
		controllers.UserUpdate(c)
		r := result()
		require.Equal(t, want, r.Response.StatusCode, r.Body)
	}
	read := func(token string, list bool) map[string]sharedtypes.UserChain {
		t.Helper()
		url := "/v2/user?user_uid=" + member.UID
		if token != self {
			url += "&chain_uid=" + a.UID
		}
		if list {
			url = "/v2/user/all-chain?chain_uid=" + a.UID
		}
		c, result := mocks.MockGinContext(db, http.MethodGet, url, nil, token)
		if list {
			controllers.UserGetAllOfChain(c)
		} else {
			controllers.UserGet(c)
		}
		r := result()
		require.Equal(t, 200, r.Response.StatusCode, r.Body)
		var users []models.User
		if list {
			require.NoError(t, json.Unmarshal([]byte(r.Body), &users))
		} else {
			users = make([]models.User, 1)
			require.NoError(t, json.Unmarshal([]byte(r.Body), &users[0]))
		}
		out := map[string]sharedtypes.UserChain{}
		for _, u := range users {
			if u.UID != member.UID {
				continue
			}
			for _, m := range u.Chains {
				out[m.ChainUID] = m
			}
		}
		require.Len(t, out, 2)
		return out
	}
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	update(host, gin.H{"chain_uid": a.UID, "paused_until": future}, 403)
	update(otherHost, gin.H{"chain_uid": a.UID, "chain_paused": true}, 401)
	update(host, gin.H{"chain_uid": a.UID, "chain_paused": true}, 200)
	update(self, gin.H{"chain_uid": b.UID, "chain_paused": true}, 200)
	first := read(self, false)[a.UID]
	require.NotNil(t, first.PausedAt)
	require.Equal(t, first.PausedAt, first.Pause.Since)
	update(self, gin.H{"chain_uid": a.UID, "chain_paused": true}, 200)
	require.Equal(t, first.PausedAt, read(self, false)[a.UID].PausedAt)
	update(self, gin.H{"paused_until": future}, 200)
	for _, list := range []bool{false, true} {
		visible := read(host, list)
		require.Equal(t, "both", *visible[a.UID].Pause.Scope)
		require.Equal(t, first.PausedAt, visible[a.UID].PausedAt)
		require.Nil(t, visible[b.UID].Pause)
		require.Nil(t, visible[b.UID].PausedAt)
		require.NotNil(t, read(root, list)[b.UID].Pause)
		require.NotNil(t, read(self, list)[b.UID].Pause)
	}
	for _, m := range read(peer, true) {
		require.Nil(t, m.PausedAt)
		require.Nil(t, m.Pause)
	}
	// Both mobile clients use this exact combined request.
	update(self, gin.H{"chain_uid": a.UID, "chain_paused": false, "paused_until": past}, 200)
	state := read(self, false)
	require.False(t, state[a.UID].IsPaused)
	require.Nil(t, state[a.UID].PausedAt)
	require.Equal(t, "general", *state[a.UID].Pause.Scope)
	require.True(t, state[b.UID].IsPaused)
	require.Equal(t, "both", *state[b.UID].Pause.Scope)
	start := state[a.UID].Pause.Since
	require.NotNil(t, start)
	update(self, gin.H{"paused_until": future.Add(time.Hour)}, 200)
	require.Equal(t, start, read(self, false)[a.UID].Pause.Since)

	// Fail the profile update after the membership write to verify rollback.
	const callback = "test:fail_pause_profile"
	require.NoError(t, db.Callback().Update().Before("gorm:update").Register(callback, func(tx *gorm.DB) {
		if changes, ok := tx.Statement.Dest.(map[string]any); ok && changes["name"] == "pause-test-failure" {
			tx.AddError(errors.New("forced profile failure"))
		}
	}))
	t.Cleanup(func() { db.Callback().Update().Remove(callback) })
	update(self, gin.H{"chain_uid": b.UID, "chain_paused": false, "name": "pause-test-failure"}, 500)
	require.True(t, read(self, false)[b.UID].IsPaused)
	update(self, gin.H{"paused_until": past}, 200)
	for _, m := range read(self, false) {
		require.False(t, m.Pause.Active)
		require.Nil(t, m.PausedAt)
	}
	update(self, gin.H{"chain_uid": a.UID, "chain_paused": true}, 200)
	require.True(t, read(self, false)[a.UID].PausedAt.After(*first.PausedAt))

	// A root admin may end a general pause without clearing Loop flags.
	update(root, gin.H{"paused_until": future}, 200)
	update(root, gin.H{"paused_until": past}, 200)
	state = read(self, false)
	require.Equal(t, "loop", *state[a.UID].Pause.Scope)
	require.False(t, state[b.UID].Pause.Active)

	// Existing general pauses have no trustworthy start, even after extension.
	require.NoError(t, db.Model(member).Updates(map[string]any{"paused_until": future, "paused_at": nil}).Error)
	update(self, gin.H{"paused_until": future.Add(time.Hour)}, 200)
	require.Nil(t, read(self, false)[b.UID].Pause.Since)
	require.NoError(t, db.Model(member).Update("paused_until", past).Error)
	update(self, gin.H{"paused_until": future}, 200)
	require.NotNil(t, read(self, false)[b.UID].Pause.Since)
}

func TestPauseRouteNeighbours(t *testing.T) {
	distance := 1
	chain, viewer, token := mocks.MockChainAndUser(t, db, mocks.MockChainAndUserOptions{
		RoutePrivacy: &distance, RouteOrderIndex: 1, IsPausedLoopOnly: true,
	})
	require.NoError(t, db.Model(chain).Update("allow_map", true).Error)
	mocks.MockUser(t, db, chain.ID, mocks.MockChainAndUserOptions{RouteOrderIndex: 2, IsPausedLoopOnly: true})
	mocks.MockUser(t, db, chain.ID, mocks.MockChainAndUserOptions{RouteOrderIndex: 3, IsNotActive: true})
	expired, _ := mocks.MockUser(t, db, chain.ID, mocks.MockChainAndUserOptions{RouteOrderIndex: 4})
	require.NoError(t, db.Model(expired).Update("paused_until", time.Now().Add(-time.Hour)).Error)
	mocks.MockUser(t, db, chain.ID, mocks.MockChainAndUserOptions{RouteOrderIndex: 5})
	previous, _ := mocks.MockUser(t, db, chain.ID, mocks.MockChainAndUserOptions{RouteOrderIndex: 6})
	url := "/v2/route/coordinates?chain_uid=" + chain.UID + "&user_uid=" + viewer.UID
	c, result := mocks.MockGinContext(db, http.MethodGet, url, nil, token)
	controllers.GetRouteCoordinates(c)
	r := result()
	require.Equal(t, 200, r.Response.StatusCode, r.Body)
	var coordinates []sharedtypes.RouteCoordinatesGetResponseItem
	require.NoError(t, json.Unmarshal([]byte(r.Body), &coordinates))
	var visible []string
	for _, item := range coordinates {
		visible = append(visible, item.UserUID)
	}
	// The viewer remains the anchor even when paused. Only active neighbours
	// should have identifiable coordinates, in the original route order.
	require.Equal(t, []string{viewer.UID, "", "", expired.UID, "", previous.UID}, visible)
}
