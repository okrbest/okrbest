// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/v8/channels/store"
)

// requireHRInactiveUser 는 「사용자 없음 · 비활성」 거절이 400 inactive_user 인지 본다.
func requireHRInactiveUser(t *testing.T, err error, msgAndArgs ...any) {
	t.Helper()
	require.Error(t, err, msgAndArgs...)
	appErr := model.AsAppError(err)
	assert.Equal(t, 400, appErr.StatusCode, msgAndArgs...)
	assert.Equal(t, "app.hr_integration.inactive_user.app_error", appErr.Id, msgAndArgs...)
}

// requireInvalidHRState 는 state 거절이 「잘못된 요청(400)」인지 본다. DB 오류(500)로 새지 않아야 한다.
func requireInvalidHRState(t *testing.T, err error, msgAndArgs ...any) {
	t.Helper()
	require.Error(t, err, msgAndArgs...)
	appErr := model.AsAppError(err)
	assert.Equal(t, 400, appErr.StatusCode, msgAndArgs...)
	assert.Equal(t, "app.hr_integration.invalid_state.app_error", appErr.Id, msgAndArgs...)
}

func TestHRLinkKeyStorage(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	userID := th.BasicUser.Id

	key, err := th.App.GetHRLinkKey(userID)
	require.NoError(t, err)
	assert.Equal(t, "", key, "처음에는 없다")

	require.NoError(t, th.App.SaveHRLinkKey(th.Context, userID, "link-key-1"))
	key, err = th.App.GetHRLinkKey(userID)
	require.NoError(t, err)
	assert.Equal(t, "link-key-1", key)

	require.NoError(t, th.App.SaveHRLinkKey(th.Context, userID, "link-key-2"), "다시 맺으면 덮어쓴다")
	key, err = th.App.GetHRLinkKey(userID)
	require.NoError(t, err)
	assert.Equal(t, "link-key-2", key)

	sys, sErr := th.App.Srv().Store().System().GetByName("HRLink_" + userID)
	require.NoError(t, sErr)
	assert.Equal(t, "link-key-2", sys.Value, "Systems 표의 HRLink_<userId> 에 둔다")

	require.NoError(t, th.App.DeleteHRLinkKey(userID))
	key, err = th.App.GetHRLinkKey(userID)
	require.NoError(t, err)
	assert.Equal(t, "", key)
	require.NoError(t, th.App.DeleteHRLinkKey(userID), "없는 열쇠를 지워도 오류가 아니다")
}

func TestHRLinkKeyRequiresActiveUser(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)

	t.Run("빈 사용자 id 는 저장하지 않는다", func(t *testing.T) {
		requireHRInactiveUser(t, th.App.SaveHRLinkKey(th.Context, "", "link-key"))
		_, err := th.App.Srv().Store().System().GetByName(model.HRLinkSystemKey(""))
		require.Error(t, err)
	})

	t.Run("영구 삭제된 사용자에게 늦게 온 열쇠는 저장하지 않는다", func(t *testing.T) {
		user := th.CreateUser(t)
		require.Nil(t, th.App.PermanentDeleteUser(th.Context, user))
		requireHRInactiveUser(t, th.App.SaveHRLinkKey(th.Context, user.Id, "late-link-key"))
		_, err := th.App.Srv().Store().System().GetByName(model.HRLinkSystemKey(user.Id))
		require.Error(t, err)
	})

	t.Run("다른 노드에서 지워져 캐시에만 남은 사용자에게도 저장하지 않는다", func(t *testing.T) {
		user := th.CreateUser(t)
		_, err := th.App.Srv().Store().User().Get(th.Context, user.Id) // 캐시에 활성 사용자를 올린다
		require.NoError(t, err)
		// 캐시 층을 거치지 않고 DB 만 바꾼다 — 다른 노드의 비활성화를 흉내 낸다.
		_, err = th.SQLStore.GetMaster().Exec("UPDATE Users SET DeleteAt = ? WHERE Id = ?", model.GetMillis(), user.Id)
		require.NoError(t, err)

		requireHRInactiveUser(t, th.App.SaveHRLinkKey(th.Context, user.Id, "link-key"))
	})

	t.Run("비활성 사용자에게는 저장하지 않는다", func(t *testing.T) {
		user := th.CreateUser(t)
		_, appErr := th.App.UpdateActive(th.Context, user, false)
		require.Nil(t, appErr)
		requireHRInactiveUser(t, th.App.SaveHRLinkKey(th.Context, user.Id, "link-key"))
		key, err := th.App.GetHRLinkKey(user.Id)
		require.NoError(t, err)
		assert.Equal(t, "", key)
	})
}

func TestHRState(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	userID := th.BasicUser.Id

	t.Run("만든 사용자가 한 번 쓴다", func(t *testing.T) {
		state, err := th.App.CreateHRState(userID)
		require.NoError(t, err)
		assert.Regexp(t, `^[a-z0-9]{64}$`, state, "인사는 영숫자만 받는다")

		require.NoError(t, th.App.ConsumeHRState(userID, state))
		requireInvalidHRState(t, th.App.ConsumeHRState(userID, state), "두 번째는 거절")
	})

	t.Run("남의 state 는 거절한다", func(t *testing.T) {
		state, err := th.App.CreateHRState(th.BasicUser2.Id)
		require.NoError(t, err)
		requireInvalidHRState(t, th.App.ConsumeHRState(userID, state))
	})

	t.Run("10분 지난 state 는 거절한다", func(t *testing.T) {
		tok := model.NewToken(model.TokenTypeHRState, userID)
		tok.CreateAt = model.GetMillis() - (10*time.Minute + time.Second).Milliseconds()
		require.NoError(t, th.App.Srv().Store().Token().Save(tok))
		requireInvalidHRState(t, th.App.ConsumeHRState(userID, tok.Token))
	})

	t.Run("10분 안의 state 는 받는다", func(t *testing.T) {
		tok := model.NewToken(model.TokenTypeHRState, userID)
		tok.CreateAt = model.GetMillis() - (9 * time.Minute).Milliseconds()
		require.NoError(t, th.App.Srv().Store().Token().Save(tok))
		require.NoError(t, th.App.ConsumeHRState(userID, tok.Token))
	})

	t.Run("다른 종류의 토큰은 거절하고 지우지 않는다", func(t *testing.T) {
		for _, typ := range []string{model.TokenTypePasswordRecovery, model.TokenTypeTeamInvitation, model.TokenTypeGuestInvitation} {
			tok := model.NewToken(typ, userID)
			require.NoError(t, th.App.Srv().Store().Token().Save(tok))
			requireInvalidHRState(t, th.App.ConsumeHRState(userID, tok.Token), typ)
			_, err := th.App.Srv().Store().Token().GetByToken(tok.Token)
			require.NoError(t, err, "%s 토큰은 남는다", typ)
		}
	})

	t.Run("형식이 다른 state 는 DB 오류 없이 거절한다", func(t *testing.T) {
		for name, bad := range map[string]string{
			"빈 값":      "",
			"NUL":      "bad\x00state",
			"깨진 UTF-8": "\xff\xfe" + strings.Repeat("a", 62),
			"대문자 64자":  strings.Repeat("A", 64),
			"63자":      strings.Repeat("a", 63),
			"65자":      strings.Repeat("a", 65),
		} {
			requireInvalidHRState(t, th.App.ConsumeHRState(userID, bad), name)
		}
	})

	t.Run("빈 사용자 id 는 state 를 만들지도 받지도 않는다", func(t *testing.T) {
		_, err := th.App.CreateHRState("")
		requireHRInactiveUser(t, err)

		tok := model.NewToken(model.TokenTypeHRState, "")
		require.NoError(t, th.App.Srv().Store().Token().Save(tok))
		requireInvalidHRState(t, th.App.ConsumeHRState("", tok.Token))
	})
}

func TestPermanentDeleteUserRemovesHRLink(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)

	user := th.CreateUser(t)
	require.NoError(t, th.App.SaveHRLinkKey(th.Context, user.Id, "link-key"))

	require.Nil(t, th.App.PermanentDeleteUser(th.Context, user))

	_, err := th.App.Srv().Store().System().GetByName("HRLink_" + user.Id)
	var nfErr *store.ErrNotFound
	require.ErrorAs(t, err, &nfErr, "영구 삭제 뒤 열쇠가 없다")
}
