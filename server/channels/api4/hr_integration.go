// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
)

// 인사(newhr) 연동 — 계획 2절 「두 서버 사이의 약속」을 따른다.
// 오류 응답과 로그에 비밀 · 연결 열쇠 · 입장권 · 코드 · state 를 싣지 않는다.

const (
	hrHeaderSecret  = "X-Messenger-Secret"
	hrPathLink      = "/org/login/messenger/link"
	hrPathTicket    = "/org/login/messenger/ticket"
	hrPathLogin     = "/org/login"
	hrPathEnter     = "/org/login/messenger/enter"
	hrPathHome      = "/org"
	hrMaxBodyBytes  = 64 << 10
	hrMaxLinkKeyLen = 1024 // HRLinks.LinkKey 열 크기
)

// hrRequestTimeout 은 인사 호출 한 번의 제한 시간이다. 시험에서만 줄인다.
var hrRequestTimeout = 5 * time.Second

var errHRUnlinked = errors.New("hr: unlinked")

func (api *API) InitHRIntegration() {
	api.BaseRoutes.APIRoot.Handle("/hr/open", api.APISessionRequired(openHR)).Methods(http.MethodPost)
	api.BaseRoutes.APIRoot.Handle("/hr/callback", api.APISessionRequired(hrCallback)).Methods(http.MethodGet)
}

// hrSiteURL 은 연동이 갖춰졌을 때 끝의 / 를 지운 인사 주소를 돌려준다. 갖춰지지 않았으면 c.Err 를 채운다.
// OAuth 앱 · 개인 액세스 토큰 · 봇 세션은 거절한다 — 메신저 API 권한이 인사 로그인으로 넓어지지 않게 한다.
func hrSiteURL(c *Context, where string) (string, bool) {
	settings := c.App.Config().HRIntegrationSettings
	if !settings.IsReady() {
		c.Err = model.NewAppError(where, "api.hr_integration.disabled.app_error", nil, "", http.StatusNotImplemented)
		return "", false
	}
	if c.AppContext.Session().IsIntegration() {
		c.Err = model.NewAppError(where, "api.hr_integration.session_not_allowed.app_error", nil, "", http.StatusForbidden)
		return "", false
	}
	return strings.TrimRight(*settings.SiteURL, "/"), true
}

// isValidHRValue 는 인사가 준 열쇠 · 입장권이 비어 있지 않고, 상한 안이며, 공백 · 제어 문자 없이
// 눈에 보이는 ASCII 만으로 되어 있는지 본다. 문자 집합을 더 좁히는 것은 두 서버의 약속에 없다.
func isValidHRValue(v string, maxLen int) bool {
	if v == "" || len(v) > maxLen {
		return false
	}
	for i := range len(v) {
		if v[i] < 0x21 || v[i] > 0x7e {
			return false
		}
	}
	return true
}

func hrLoginURL(siteURL, state string) string {
	return siteURL + hrPathLogin + "?" + url.Values{"mstate": {state}}.Encode()
}

func openHR(c *Context, w http.ResponseWriter, r *http.Request) {
	siteURL, ok := hrSiteURL(c, "openHR")
	if !ok {
		return
	}

	auditRec := c.MakeAuditRecord(model.AuditEventOpenHR, model.AuditStatusFail)
	defer c.LogAuditRec(auditRec)

	userID := c.AppContext.Session().UserId

	key, err := c.App.GetHRLinkKey(userID)
	if err != nil {
		c.Err = model.AsAppError(err)
		return
	}

	var target, mode string
	if key != "" {
		ticket, callErr := hrRequestTicket(c, siteURL, key)
		switch {
		case callErr == nil:
			target, mode = siteURL+hrPathEnter+"#t="+url.QueryEscape(ticket), "ticket"
		case errors.Is(callErr, errHRUnlinked):
			// 인사가 열쇠를 무효라고 했을 때만, 그리고 그 사이 다른 탭이 새 열쇠를 저장하지 않았을 때만 지운다.
			deleted, delErr := c.App.DeleteHRLinkKeyIfMatches(userID, key)
			if delErr != nil {
				c.Err = model.AsAppError(delErr)
				return
			}
			if deleted {
				c.Logger.Info("HR link key was rejected by HR and removed")
			}
		default:
			c.Logger.Warn("Failed to get an HR ticket", mlog.Err(callErr))
			c.Err = model.NewAppError("openHR", "api.hr_integration.hr_unavailable.app_error", nil, "", http.StatusBadGateway)
			return
		}
	}

	if target == "" {
		state, stateErr := c.App.CreateHRState(userID)
		if stateErr != nil {
			c.Err = model.AsAppError(stateErr)
			return
		}
		target, mode = hrLoginURL(siteURL, state), "login"
	}

	model.AddEventParameterToAuditRec(auditRec, "mode", mode)
	auditRec.Success()

	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(map[string]string{"url": target}); err != nil {
		c.Logger.Warn("Error writing response", mlog.Err(err))
	}
}

func hrCallback(c *Context, w http.ResponseWriter, r *http.Request) {
	siteURL, ok := hrSiteURL(c, "hrCallback")
	if !ok {
		return
	}

	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		c.Err = model.NewAppError("hrCallback", "api.hr_integration.invalid_callback.app_error", nil, "", http.StatusBadRequest)
		return
	}

	auditRec := c.MakeAuditRecord(model.AuditEventLinkHR, model.AuditStatusFail)
	defer c.LogAuditRec(auditRec)

	userID := c.AppContext.Session().UserId
	if err := c.App.ConsumeHRState(userID, state); err != nil {
		c.Err = model.AsAppError(err)
		return
	}

	key, err := hrRequestLink(c, siteURL, code, state, userID)
	if err != nil {
		// 있던 열쇠는 건드리지 않는다.
		c.Logger.Warn("Failed to link with HR", mlog.Err(err))
		c.Err = model.NewAppError("hrCallback", "api.hr_integration.link_failed.app_error", nil, "", http.StatusBadGateway)
		return
	}

	if err := c.App.SaveHRLinkKey(c.AppContext, userID, key); err != nil {
		c.Err = model.AsAppError(err)
		return
	}

	auditRec.Success()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, siteURL+hrPathHome, http.StatusFound)
}

func hrRequestTicket(c *Context, siteURL, key string) (string, error) {
	var out struct {
		Ticket string `json:"ticket"`
	}
	if err := hrPost(c, siteURL+hrPathTicket, map[string]string{"linkKey": key}, &out); err != nil {
		return "", err
	}
	if !isValidHRValue(out.Ticket, hrMaxLinkKeyLen) {
		return "", errors.New("hr: invalid ticket")
	}
	return out.Ticket, nil
}

func hrRequestLink(c *Context, siteURL, code, state, userID string) (string, error) {
	var out struct {
		LinkKey string `json:"linkKey"`
	}
	body := map[string]string{"code": code, "state": state, "messengerUserId": userID}
	if err := hrPost(c, siteURL+hrPathLink, body, &out); err != nil {
		return "", err
	}
	if !isValidHRValue(out.LinkKey, hrMaxLinkKeyLen) {
		return "", errors.New("hr: invalid link key")
	}
	return out.LinkKey, nil
}

// hrPost 는 인사에 서버 간 비밀을 실어 POST 한다. 리디렉션을 따르지 않고 hrRequestTimeout 에서 끊는다.
// 200 이면 몸을 out 에 푼다. 정확히 401 {"error":"unlinked"} 이면 errHRUnlinked 를 돌려준다.
// 돌려주는 오류에는 상태 코드만 담고 응답 몸 · 비밀을 담지 않는다.
func hrPost(c *Context, target string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.AppContext.Context(), hrRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return errors.New("hr: bad request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(hrHeaderSecret, model.HRSharedSecret())

	client := c.App.HTTPService().MakeClient(true)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("hr: timeout")
		}
		return errors.New("hr: request failed")
	}
	defer resp.Body.Close()

	// 상한보다 한 바이트 더 읽어, 넘으면 잘린 앞부분을 몸으로 다루지 않고 통째로 거절한다.
	data, err := io.ReadAll(io.LimitReader(resp.Body, hrMaxBodyBytes+1))
	if err != nil {
		return errors.New("hr: read failed")
	}
	if len(data) > hrMaxBodyBytes {
		return errors.New("hr: response body too large")
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		if err := json.Unmarshal(data, out); err != nil {
			return errors.New("hr: bad response body")
		}
		return nil
	case resp.StatusCode == http.StatusUnauthorized && isHRUnlinked(data):
		return errHRUnlinked
	default:
		return &hrStatusError{status: resp.StatusCode}
	}
}

type hrStatusError struct{ status int }

func (e *hrStatusError) Error() string { return "hr: unexpected status " + http.StatusText(e.status) }

// isHRUnlinked 는 응답 몸이 정확히 {"error":"unlinked"} 인지 본다. 공백 차이는 받고,
// 키가 둘 이상이거나(중복 키 포함) 값이 문자열이 아니거나 뒤에 다른 값이 오면 거절한다.
func isHRUnlinked(data []byte) bool {
	dec := json.NewDecoder(bytes.NewReader(data))
	want := []json.Token{json.Delim('{'), "error", "unlinked", json.Delim('}')}
	for _, w := range want {
		tok, err := dec.Token()
		if err != nil || tok != w {
			return false
		}
	}
	_, err := dec.Token()
	return errors.Is(err, io.EOF)
}
