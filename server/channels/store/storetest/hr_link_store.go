// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package storetest

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/request"
	"github.com/mattermost/mattermost/server/v8/channels/store"
)

func TestHRLinkStore(t *testing.T, rctx request.CTX, ss store.Store) {
	t.Run("Get", func(t *testing.T) { testHRLinkGet(t, ss) })
	t.Run("Upsert", func(t *testing.T) { testHRLinkUpsert(t, rctx, ss) })
	t.Run("Delete", func(t *testing.T) { testHRLinkDelete(t, rctx, ss) })
	t.Run("DeleteIfMatches", func(t *testing.T) { testHRLinkDeleteIfMatches(t, rctx, ss) })
	t.Run("UserRow", func(t *testing.T) { testHRLinkUserRow(t, rctx, ss) })
}

func saveHRLinkUser(t *testing.T, rctx request.CTX, ss store.Store) string {
	t.Helper()
	user, err := ss.User().Save(rctx, &model.User{Email: MakeEmail(), Username: model.NewUsername()})
	require.NoError(t, err)
	return user.Id
}

func requireNoHRLink(t *testing.T, ss store.Store, userID string) {
	t.Helper()
	_, err := ss.HRLink().Get(userID)
	var nfErr *store.ErrNotFound
	require.ErrorAs(t, err, &nfErr)
}

func testHRLinkGet(t *testing.T, ss store.Store) {
	requireNoHRLink(t, ss, model.NewId())
}

func testHRLinkUpsert(t *testing.T, rctx request.CTX, ss store.Store) {
	userID, otherID := saveHRLinkUser(t, rctx, ss), saveHRLinkUser(t, rctx, ss)
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: otherID, LinkKey: "other-key", CreateAt: 500, UpdateAt: 500}))

	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "key-1", CreateAt: 1000, UpdateAt: 1000}))
	link, err := ss.HRLink().Get(userID)
	require.NoError(t, err)
	assert.Equal(t, &model.HRLink{UserId: userID, LinkKey: "key-1", CreateAt: 1000, UpdateAt: 1000}, link)

	// 다시 연결하면 열쇠와 UpdateAt 만 바뀌고 처음 연결한 시각은 남는다.
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "key-2", CreateAt: 2000, UpdateAt: 2000}))
	link, err = ss.HRLink().Get(userID)
	require.NoError(t, err)
	assert.Equal(t, &model.HRLink{UserId: userID, LinkKey: "key-2", CreateAt: 1000, UpdateAt: 2000}, link)

	// 시각을 먼저 정한 저장이 늦게 끝나도 UpdateAt 은 뒤로 가지 않는다.
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "key-3", CreateAt: 900, UpdateAt: 900}))
	link, err = ss.HRLink().Get(userID)
	require.NoError(t, err)
	assert.Equal(t, &model.HRLink{UserId: userID, LinkKey: "key-3", CreateAt: 1000, UpdateAt: 2000}, link)

	other, err := ss.HRLink().Get(otherID)
	require.NoError(t, err)
	assert.Equal(t, "other-key", other.LinkKey, "다른 사용자의 열쇠는 그대로다")

	// api4 가 받는 가장 긴 열쇠(1024자)가 들어간다. 넘치면 거절하되 오류에 열쇠를 싣지 않는다.
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: strings.Repeat("k", 1024)}))
	tooLong := strings.Repeat("k", 1025)
	err = ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: tooLong})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), tooLong)
}

func testHRLinkDelete(t *testing.T, rctx request.CTX, ss store.Store) {
	userID, otherID := saveHRLinkUser(t, rctx, ss), saveHRLinkUser(t, rctx, ss)
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "key"}))
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: otherID, LinkKey: "key-other"}))

	require.NoError(t, ss.HRLink().Delete(userID))
	requireNoHRLink(t, ss, userID)
	require.NoError(t, ss.HRLink().Delete(userID), "없는 연결을 지워도 오류가 아니다")

	_, err := ss.HRLink().Get(otherID)
	require.NoError(t, err)
}

func testHRLinkDeleteIfMatches(t *testing.T, rctx request.CTX, ss store.Store) {
	userID, otherID := saveHRLinkUser(t, rctx, ss), saveHRLinkUser(t, rctx, ss)
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: otherID, LinkKey: "new-key"}), "다른 사용자가 같은 값을 가진다")

	deleted, err := ss.HRLink().DeleteIfMatches(userID, "new-key")
	require.NoError(t, err)
	assert.False(t, deleted, "이 사용자의 연결이 없다")

	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "new-key"}))
	deleted, err = ss.HRLink().DeleteIfMatches(userID, "old-key")
	require.NoError(t, err)
	assert.False(t, deleted)
	link, err := ss.HRLink().Get(userID)
	require.NoError(t, err)
	assert.Equal(t, "new-key", link.LinkKey, "그 사이 저장된 새 열쇠는 남는다")

	deleted, err = ss.HRLink().DeleteIfMatches(userID, "new-key")
	require.NoError(t, err)
	assert.True(t, deleted)
	requireNoHRLink(t, ss, userID)

	other, err := ss.HRLink().Get(otherID)
	require.NoError(t, err)
	assert.Equal(t, "new-key", other.LinkKey, "값이 같아도 다른 사용자의 연결은 남는다")
}

// 사용자 행이 없으면 연결도 없다. 어느 경로로 지워도, 연결을 모르는 옛 서버가 지워도 같다.
func testHRLinkUserRow(t *testing.T, rctx request.CTX, ss store.Store) {
	userID := saveHRLinkUser(t, rctx, ss)
	require.NoError(t, ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "key"}))
	require.NoError(t, ss.User().PermanentDelete(rctx, userID))
	requireNoHRLink(t, ss, userID)

	err := ss.HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: "late-secret-key"})
	var nfErr *store.ErrNotFound
	require.ErrorAs(t, err, &nfErr, "지워진 사용자에게는 저장하지 않는다")
	assert.NotContains(t, err.Error(), "late-secret-key")
	requireNoHRLink(t, ss, userID)
}
