// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/request"
	"github.com/mattermost/mattermost/server/v8/channels/store"
)

// hrStateMaxAge 는 인사 로그인으로 보낸 state 를 받는 기한이다. Tokens 표의 정리 기한(48시간)과 따로 본다.
const hrStateMaxAge = 10 * time.Minute

// hrStateFormat 은 model.NewToken 이 만드는 값의 형식이다. 다른 값은 DB 에 묻지 않고 거절한다.
var hrStateFormat = regexp.MustCompile(`^[a-z0-9]{64}$`)

func hrInactiveUserError(where string) error {
	return model.NewAppError(where, "app.hr_integration.inactive_user.app_error", nil, "", http.StatusBadRequest)
}

// CreateHRState 는 이 사용자에게 묶인 일회용 state 를 만든다. 값은 소문자 · 숫자 64자다.
func (a *App) CreateHRState(userID string) (string, error) {
	if userID == "" {
		return "", hrInactiveUserError("CreateHRState")
	}
	token := model.NewToken(model.TokenTypeHRState, userID)
	if err := a.Srv().Store().Token().Save(token); err != nil {
		return "", model.NewAppError("CreateHRState", "app.hr_integration.save_state.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	return token.Token, nil
}

// ConsumeHRState 는 state 를 한 번만 꺼낸다. 종류가 다르거나, 다른 사용자의 것이거나, 10분이 지났으면 거절한다.
// 오류에는 state 값을 싣지 않는다.
func (a *App) ConsumeHRState(userID, state string) error {
	invalid := func() error {
		return model.NewAppError("ConsumeHRState", "app.hr_integration.invalid_state.app_error", nil, "", http.StatusBadRequest)
	}
	if userID == "" || !hrStateFormat.MatchString(state) {
		return invalid()
	}

	token, err := a.Srv().Store().Token().ConsumeOnce(model.TokenTypeHRState, state)
	if err != nil {
		if _, ok := errors.AsType[*store.ErrNotFound](err); ok {
			return invalid()
		}
		return model.NewAppError("ConsumeHRState", "app.hr_integration.consume_state.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}

	if token.Extra != userID || model.GetMillis()-token.CreateAt > hrStateMaxAge.Milliseconds() {
		return invalid()
	}
	return nil
}

// GetHRLinkKey 는 이 사용자의 연결 열쇠를 읽는다. 없으면 빈 문자열이다.
func (a *App) GetHRLinkKey(userID string) (string, error) {
	link, err := a.Srv().Store().HRLink().Get(userID)
	if err != nil {
		if _, ok := errors.AsType[*store.ErrNotFound](err); ok {
			return "", nil
		}
		return "", model.NewAppError("GetHRLinkKey", "app.hr_integration.get_link.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	return link.LinkKey, nil
}

// SaveHRLinkKey 는 연결 열쇠를 저장한다. 있던 열쇠는 덮어쓴다.
// 인사 응답을 기다리는 사이 사용자가 비활성 · 영구 삭제되었으면 저장하지 않는다.
// 다른 노드의 삭제를 놓치지 않도록 캐시를 거치지 않고 주 DB 에서 확인한다.
func (a *App) SaveHRLinkKey(rctx request.CTX, userID, key string) error {
	if userID == "" {
		return hrInactiveUserError("SaveHRLinkKey")
	}
	users, err := a.Srv().Store().User().GetProfileByIds(RequestContextWithMaster(rctx), []string{userID}, nil, false)
	if err != nil {
		return model.NewAppError("SaveHRLinkKey", "app.hr_integration.save_link.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	if len(users) != 1 || users[0].DeleteAt != 0 {
		return hrInactiveUserError("SaveHRLinkKey")
	}

	now := model.GetMillis()
	if err := a.Srv().Store().HRLink().Upsert(&model.HRLink{UserId: userID, LinkKey: key, CreateAt: now, UpdateAt: now}); err != nil {
		// 위에서 확인한 뒤 영구 삭제되었다.
		if _, ok := errors.AsType[*store.ErrNotFound](err); ok {
			return hrInactiveUserError("SaveHRLinkKey")
		}
		return model.NewAppError("SaveHRLinkKey", "app.hr_integration.save_link.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	return nil
}

// DeleteHRLinkKey 는 연결 열쇠를 지운다. 없어도 오류가 아니다.
func (a *App) DeleteHRLinkKey(userID string) error {
	if err := a.Srv().Store().HRLink().Delete(userID); err != nil {
		return model.NewAppError("DeleteHRLinkKey", "app.hr_integration.delete_link.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	return nil
}

// DeleteHRLinkKeyIfMatches 는 저장된 열쇠가 key 와 같을 때만 지운다. 인사가 무효라고 한 열쇠를 지우는 사이
// 다른 탭이 새 열쇠를 저장했으면 그 열쇠는 남긴다.
func (a *App) DeleteHRLinkKeyIfMatches(userID, key string) (bool, error) {
	deleted, err := a.Srv().Store().HRLink().DeleteIfMatches(userID, key)
	if err != nil {
		return false, model.NewAppError("DeleteHRLinkKeyIfMatches", "app.hr_integration.delete_link.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	return deleted, nil
}
