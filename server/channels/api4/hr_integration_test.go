// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
)

func TestHRIntegrationConfigWritePermission(t *testing.T) {
	th := Setup(t)

	const original = "https://hr.example.com"
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.HRIntegrationSettings.Enable = false
		*cfg.HRIntegrationSettings.SiteURL = original
	})

	t.Run("통합 CORS 쓰기 권한만 있는 사용자는 인사 연동 설정을 바꾸지 못한다", func(t *testing.T) {
		th.AddPermissionToRole(t, model.PermissionSysconsoleWriteIntegrationsCors.Id, model.SystemUserRoleId)
		defer th.RemovePermissionFromRole(t, model.PermissionSysconsoleWriteIntegrationsCors.Id, model.SystemUserRoleId)
		th.AddPermissionToRole(t, model.PermissionSysconsoleReadIntegrationsCors.Id, model.SystemUserRoleId)
		defer th.RemovePermissionFromRole(t, model.PermissionSysconsoleReadIntegrationsCors.Id, model.SystemUserRoleId)

		t.Run("PUT /config", func(t *testing.T) {
			cfg, _, err := th.Client.GetConfig(context.Background())
			require.NoError(t, err)
			require.NotNil(t, cfg.HRIntegrationSettings.SiteURL, "읽기 권한으로는 보인다")

			cfg.HRIntegrationSettings.Enable = model.NewPointer(true)
			cfg.HRIntegrationSettings.SiteURL = model.NewPointer("https://evil.example.com")
			cfg.ServiceSettings.AllowCorsFrom = model.NewPointer("https://cors-put.example.com")
			_, _, err = th.Client.UpdateConfig(context.Background(), cfg)
			require.NoError(t, err)

			assert.Equal(t, "https://cors-put.example.com", *th.App.Config().ServiceSettings.AllowCorsFrom, "같은 요청의 CORS 값은 바뀐다")
			assert.Equal(t, original, *th.App.Config().HRIntegrationSettings.SiteURL)
			assert.False(t, *th.App.Config().HRIntegrationSettings.Enable)
		})

		t.Run("PUT /config/patch", func(t *testing.T) {
			patch := &model.Config{
				ServiceSettings:       model.ServiceSettings{AllowCorsFrom: model.NewPointer("https://cors-patch.example.com")},
				HRIntegrationSettings: model.HRIntegrationSettings{Enable: model.NewPointer(true), SiteURL: model.NewPointer("https://evil.example.com")},
			}
			_, _, err := th.Client.PatchConfig(context.Background(), patch)
			require.NoError(t, err)

			assert.Equal(t, "https://cors-patch.example.com", *th.App.Config().ServiceSettings.AllowCorsFrom, "같은 요청의 CORS 값은 바뀐다")
			assert.Equal(t, original, *th.App.Config().HRIntegrationSettings.SiteURL)
			assert.False(t, *th.App.Config().HRIntegrationSettings.Enable)
		})
	})

	t.Run("시스템 관리자는 바꾼다", func(t *testing.T) {
		cfg, _, err := th.SystemAdminClient.GetConfig(context.Background())
		require.NoError(t, err)

		cfg.HRIntegrationSettings.Enable = model.NewPointer(true)
		cfg.HRIntegrationSettings.SiteURL = model.NewPointer("https://hr2.example.com")
		_, _, err = th.SystemAdminClient.UpdateConfig(context.Background(), cfg)
		require.NoError(t, err)

		assert.Equal(t, "https://hr2.example.com", *th.App.Config().HRIntegrationSettings.SiteURL)
		assert.True(t, *th.App.Config().HRIntegrationSettings.Enable)
	})

	t.Run("http 운영 주소는 저장하지 않는다", func(t *testing.T) {
		cfg, _, err := th.SystemAdminClient.GetConfig(context.Background())
		require.NoError(t, err)

		before := *th.App.Config().HRIntegrationSettings.SiteURL

		cfg.HRIntegrationSettings.Enable = model.NewPointer(true)
		cfg.HRIntegrationSettings.SiteURL = model.NewPointer("http://hr.example.com")
		_, resp, err := th.SystemAdminClient.UpdateConfig(context.Background(), cfg)
		require.Error(t, err)
		CheckBadRequestStatus(t, resp)
		assert.Equal(t, before, *th.App.Config().HRIntegrationSettings.SiteURL)
	})
}

// ---- O5 · O8: open · callback ----

const (
	testHRSecret = "hr-shared-secret-for-test"
	testHRKey    = "link-key-for-test"
)

// fakeHR 은 인사 서버 ②③ 을 흉내 낸다. 응답은 시험마다 바꾼다.
type fakeHR struct {
	srv *httptest.Server

	mu        sync.Mutex
	linkResp  func(w http.ResponseWriter)
	ticketRsp func(w http.ResponseWriter)
	requests  []fakeHRRequest
}

type fakeHRRequest struct {
	path   string
	secret string
	body   map[string]string
}

func newFakeHR(t *testing.T) *fakeHR {
	f := &fakeHR{}
	f.linkResp = jsonResp(http.StatusOK, `{"linkKey":"new-link-key"}`)
	f.ticketRsp = jsonResp(http.StatusOK, `{"ticket":"ticket-abc"}`)
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.requests = append(f.requests, fakeHRRequest{path: r.URL.Path, secret: r.Header.Get("X-Messenger-Secret"), body: body})
		link, ticket := f.linkResp, f.ticketRsp
		f.mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/org/login/messenger/link":
			link(w)
		case r.Method == http.MethodPost && r.URL.Path == "/org/login/messenger/ticket":
			ticket(w)
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeHR) set(link, ticket func(w http.ResponseWriter)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if link != nil {
		f.linkResp = link
	}
	if ticket != nil {
		f.ticketRsp = ticket
	}
	f.requests = nil
}

func (f *fakeHR) calls() []fakeHRRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeHRRequest(nil), f.requests...)
}

func jsonResp(status int, body string) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// hrTest 는 인사 연동을 켠 시험 환경이다.
type hrTest struct {
	th     *TestHelper
	hr     *fakeHR
	userID string
}

func setupHR(t *testing.T) *hrTest {
	t.Setenv(model.HRSharedSecretEnv, testHRSecret)
	return setupHRWith(t, Setup(t).InitBasic(t))
}

func setupHRWith(t *testing.T, th *TestHelper) *hrTest {
	hr := newFakeHR(t)
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.HRIntegrationSettings.Enable = true
		*cfg.HRIntegrationSettings.SiteURL = hr.srv.URL
	})
	return &hrTest{th: th, hr: hr, userID: th.BasicUser.Id}
}

// do 는 리디렉션을 따르지 않고 기본 사용자 세션으로 부른다.
func (h *hrTest) do(t *testing.T, method, path string) (int, http.Header, string) {
	t.Helper()
	return h.doAs(t, h.th.Client, method, path, "")
}

// doAs 는 리디렉션을 따르지 않고 client 의 세션으로 부른다. body 가 있으면 JSON 으로 보낸다.
func (h *hrTest) doAs(t *testing.T, c *model.Client4, method, path, body string) (int, http.Header, string) {
	t.Helper()
	var reqBody io.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, c.APIURL+path, reqBody)
	require.NoError(t, err)
	req.Header.Set(model.HeaderAuth, model.HeaderBearer+" "+c.AuthToken)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, resp.Header, string(b)
}

func (h *hrTest) open(t *testing.T) (int, string, string) {
	t.Helper()
	status, _, body := h.do(t, http.MethodPost, "/hr/open")
	var out struct {
		URL string `json:"url"`
	}
	if status == http.StatusOK {
		require.NoError(t, json.Unmarshal([]byte(body), &out))
	}
	return status, out.URL, body
}

func (h *hrTest) callback(t *testing.T, code, state string) (int, string, string) {
	t.Helper()
	q := url.Values{}
	if code != "" {
		q.Set("code", code)
	}
	if state != "" {
		q.Set("state", state)
	}
	status, header, body := h.do(t, http.MethodGet, "/hr/callback?"+q.Encode())
	return status, header.Get("Location"), body
}

func (h *hrTest) key(t *testing.T) string {
	t.Helper()
	k, err := h.th.App.GetHRLinkKey(h.userID)
	require.NoError(t, err)
	return k
}

func (h *hrTest) setKey(t *testing.T, k string) {
	t.Helper()
	require.NoError(t, h.th.App.SaveHRLinkKey(h.th.Context, h.userID, k))
}

// stateFromLoginURL 은 ① 주소에서 mstate 를 꺼낸다.
func (h *hrTest) stateFromLoginURL(t *testing.T, u string) string {
	t.Helper()
	require.True(t, strings.HasPrefix(u, h.hr.srv.URL+"/org/login?"), "① 주소여야 한다: %s", u)
	parsed, err := url.Parse(u)
	require.NoError(t, err)
	state := parsed.Query().Get("mstate")
	require.Regexp(t, `^[a-z0-9]{64}$`, state)
	return state
}

func assertNoSecrets(t *testing.T, s string) {
	t.Helper()
	for _, v := range []string{testHRSecret, testHRKey, "new-link-key", "ticket-abc"} {
		assert.NotContains(t, s, v)
	}
}

func TestHRDisabled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		enable bool
		secret string
	}{
		{"꺼짐", false, testHRSecret},
		{"비밀 없음", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 클라이언트 설정은 서버가 뜨거나 설정이 바뀔 때 만든다 — 환경값을 먼저 정하고 띄운다.
			t.Setenv(model.HRSharedSecretEnv, tc.secret)
			h := setupHRWith(t, Setup(t).InitBasic(t))
			h.th.App.UpdateConfig(func(cfg *model.Config) { *cfg.HRIntegrationSettings.Enable = tc.enable })
			h.setKey(t, testHRKey)

			status, _, _ := h.open(t)
			assert.Equal(t, http.StatusNotImplemented, status)

			state, err := h.th.App.CreateHRState(h.userID)
			require.NoError(t, err)
			status, _, _ = h.callback(t, "code", state)
			assert.Equal(t, http.StatusNotImplemented, status)

			assert.Empty(t, h.hr.calls(), "인사를 부르지 않는다")
			assert.Equal(t, testHRKey, h.key(t), "열쇠는 남는다")

			cfg, _, err := h.th.Client.GetClientConfig(context.Background(), "")
			require.NoError(t, err)
			assert.Equal(t, "false", cfg["HRIntegrationEnabled"])
		})
	}
}

func TestHRRequiresSession(t *testing.T) {
	h := setupHR(t)
	_, err := h.th.Client.Logout(context.Background())
	require.NoError(t, err)

	status, _, _ := h.open(t)
	assert.Equal(t, http.StatusUnauthorized, status)
	status, _, _ = h.callback(t, "code", "state")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Empty(t, h.hr.calls())
}

func TestHRRejectsIntegrationSessions(t *testing.T) {
	t.Run("OAuth 앱 세션", func(t *testing.T) {
		h := setupHR(t)
		h.setKey(t, testHRKey)
		session, appErr := h.th.App.GetSession(h.th.Client.AuthToken)
		require.Nil(t, appErr)
		session.IsOAuth = true
		h.th.App.AddSessionToCache(session)

		status, _, body := h.open(t)
		assert.Equal(t, http.StatusForbidden, status)
		assertNoSecrets(t, body)
		state, err := h.th.App.CreateHRState(h.userID)
		require.NoError(t, err)
		status, _, _ = h.callback(t, "code-1", state)
		assert.Equal(t, http.StatusForbidden, status)
		assert.Empty(t, h.hr.calls(), "인사를 부르지 않는다")
		assert.Equal(t, testHRKey, h.key(t))
	})

	t.Run("개인 액세스 토큰", func(t *testing.T) {
		h := setupHR(t)
		h.setKey(t, testHRKey)
		h.th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableUserAccessTokens = true })
		token, appErr := h.th.App.CreateUserAccessToken(h.th.Context, &model.UserAccessToken{UserId: h.userID, Description: "hr"})
		require.Nil(t, appErr)
		h.th.Client.AuthToken = token.Token

		status, _, body := h.open(t)
		assert.Equal(t, http.StatusForbidden, status)
		assertNoSecrets(t, body)
		assert.Empty(t, h.hr.calls())
	})
}

func TestHRCookieSessionNeedsCSRF(t *testing.T) {
	h := setupHR(t)
	session, appErr := h.th.App.GetSession(h.th.Client.AuthToken)
	require.Nil(t, appErr)

	post := func(csrf string) int {
		req, err := http.NewRequest(http.MethodPost, h.th.Client.APIURL+"/hr/open", nil)
		require.NoError(t, err)
		req.AddCookie(&http.Cookie{Name: model.SessionCookieToken, Value: session.Token})
		if csrf != "" {
			req.Header.Set(model.HeaderCsrfToken, csrf)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		resp.Body.Close()
		return resp.StatusCode
	}

	assert.Equal(t, http.StatusUnauthorized, post(""), "쿠키만으로는 열 수 없다")
	assert.Equal(t, http.StatusOK, post(session.GetCSRF()))
}

func TestHROpenSiteURLWithTrailingSlash(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)
	h.th.App.UpdateConfig(func(cfg *model.Config) { *cfg.HRIntegrationSettings.SiteURL = h.hr.srv.URL + "/" })

	status, u, _ := h.open(t)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, h.hr.srv.URL+"/org/login/messenger/enter#t=ticket-abc", u)
}

func TestHROpenWithoutKey(t *testing.T) {
	h := setupHR(t)

	status, u, _ := h.open(t)
	require.Equal(t, http.StatusOK, status)
	state := h.stateFromLoginURL(t, u)

	tok, err := h.th.App.Srv().Store().Token().GetByToken(state)
	require.NoError(t, err)
	assert.Equal(t, model.TokenTypeHRState, tok.Type)
	assert.Equal(t, h.userID, tok.Extra)
	assert.Empty(t, h.hr.calls(), "열쇠가 없으면 인사를 부르지 않는다")
}

func TestHROpenWithKey(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)

	status, u, _ := h.open(t)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, h.hr.srv.URL+"/org/login/messenger/enter#t=ticket-abc", u)

	calls := h.hr.calls()
	require.Len(t, calls, 1)
	assert.Equal(t, "/org/login/messenger/ticket", calls[0].path)
	assert.Equal(t, testHRSecret, calls[0].secret)
	assert.Equal(t, map[string]string{"linkKey": testHRKey}, calls[0].body)
	assert.Equal(t, testHRKey, h.key(t))
}

func TestHROpenUnlinkedDeletesKey(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)
	h.hr.set(nil, jsonResp(http.StatusUnauthorized, `{"error":"unlinked"}`))

	status, u, _ := h.open(t)
	require.Equal(t, http.StatusOK, status)
	h.stateFromLoginURL(t, u)
	assert.Equal(t, "", h.key(t), "unlinked 이면 열쇠를 지운다")
}

func TestHROpenKeepsKeyOnFailure(t *testing.T) {
	slow := func(w http.ResponseWriter) {
		time.Sleep(500 * time.Millisecond)
		jsonResp(http.StatusOK, `{"ticket":"ticket-abc"}`)(w)
	}
	for _, tc := range []struct {
		name string
		resp func(w http.ResponseWriter)
	}{
		{"400 몸 꼴 오류", jsonResp(http.StatusBadRequest, `{"error":"bad_request"}`)},
		{"403", jsonResp(http.StatusForbidden, `{"error":"forbidden"}`)},
		{"404", jsonResp(http.StatusNotFound, ``)},
		{"500", jsonResp(http.StatusInternalServerError, `{"error":"unlinked"}`)},
		{"401 이지만 다른 몸", jsonResp(http.StatusUnauthorized, `{"error":"locked"}`)},
		{"401 이지만 키가 더 있다", jsonResp(http.StatusUnauthorized, `{"error":"unlinked","x":1}`)},
		{"401 이지만 JSON 이 아니다", jsonResp(http.StatusUnauthorized, `unlinked`)},
		{"200 이지만 입장권이 비었다", jsonResp(http.StatusOK, `{"ticket":""}`)},
		{"200 이지만 입장권이 공백뿐", jsonResp(http.StatusOK, `{"ticket":"   "}`)},
		{"200 이지만 입장권에 제어 문자", jsonResp(http.StatusOK, `{"ticket":"bad\u0000ticket"}`)},
		{"200 이지만 몸이 64KiB 를 넘는다", jsonResp(http.StatusOK, `{"ticket":"ticket-abc"}`+strings.Repeat(" ", 64<<10))},
		{"401 이지만 error 키가 두 번", jsonResp(http.StatusUnauthorized, `{"error":"other","error":"unlinked"}`)},
		{"401 이지만 몸이 64KiB 를 넘는다", jsonResp(http.StatusUnauthorized, `{"error":"unlinked"}`+strings.Repeat(" ", 64<<10)+"X")},
		{"시간 초과", slow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := setupHR(t)
			restore := setHRRequestTimeout(200 * time.Millisecond)
			defer restore()
			h.setKey(t, testHRKey)
			h.hr.set(nil, tc.resp)

			status, _, body := h.open(t)
			assert.Equal(t, http.StatusBadGateway, status)
			assert.Equal(t, testHRKey, h.key(t), "열쇠는 남는다")
			assertNoSecrets(t, body)
		})
	}
}

func TestHRDoesNotFollowRedirects(t *testing.T) {
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherHits.Add(1)
		jsonResp(http.StatusOK, `{"ticket":"t","linkKey":"k"}`)(w)
	}))
	defer other.Close()
	redirect := func(w http.ResponseWriter) {
		w.Header().Set("Location", other.URL+"/steal")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}

	t.Run("open", func(t *testing.T) {
		h := setupHR(t)
		h.setKey(t, testHRKey)
		h.hr.set(nil, redirect)

		status, _, _ := h.open(t)
		assert.Equal(t, http.StatusBadGateway, status)
		assert.Equal(t, testHRKey, h.key(t))
	})

	t.Run("callback", func(t *testing.T) {
		h := setupHR(t)
		h.setKey(t, testHRKey)
		h.hr.set(redirect, nil)
		state, err := h.th.App.CreateHRState(h.userID)
		require.NoError(t, err)

		status, _, _ := h.callback(t, "code-1", state)
		assert.Equal(t, http.StatusBadGateway, status)
		assert.Equal(t, testHRKey, h.key(t))
	})

	assert.Equal(t, int32(0), otherHits.Load(), "다른 원점은 요청을 받지 않는다")
}

func TestHRCallbackLinks(t *testing.T) {
	h := setupHR(t)

	_, u, _ := h.open(t)
	state := h.stateFromLoginURL(t, u)

	status, location, _ := h.callback(t, "code-1", state)
	require.Equal(t, http.StatusFound, status)
	assert.Equal(t, h.hr.srv.URL+"/org", location)
	assert.Equal(t, "new-link-key", h.key(t))

	calls := h.hr.calls()
	require.Len(t, calls, 1)
	assert.Equal(t, "/org/login/messenger/link", calls[0].path)
	assert.Equal(t, testHRSecret, calls[0].secret)
	assert.Equal(t, map[string]string{"code": "code-1", "state": state, "messengerUserId": h.userID}, calls[0].body)

	t.Run("한 번 쓴 state 는 거절한다", func(t *testing.T) {
		h.hr.set(nil, nil)
		status, _, _ := h.callback(t, "code-2", state)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Empty(t, h.hr.calls())
	})
}

func TestHRCallbackRejectsBadState(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)
	store := h.th.App.Srv().Store().Token()

	others, err := h.th.App.CreateHRState(h.th.BasicUser2.Id)
	require.NoError(t, err)

	old := model.NewToken(model.TokenTypeHRState, h.userID)
	old.CreateAt = model.GetMillis() - (11 * time.Minute).Milliseconds()
	require.NoError(t, store.Save(old))

	cases := map[string]string{
		"남의 state":     others,
		"10분 지난 state": old.Token,
		"없는 state":     model.NewRandomString(64),
	}
	for _, typ := range []string{model.TokenTypePasswordRecovery, model.TokenTypeTeamInvitation, model.TokenTypeGuestInvitation} {
		tok := model.NewToken(typ, h.userID)
		require.NoError(t, store.Save(tok))
		cases["다른 종류 "+typ] = tok.Token
	}

	for name, state := range cases {
		t.Run(name, func(t *testing.T) {
			h.hr.set(nil, nil)
			status, _, body := h.callback(t, "code-1", state)
			assert.Equal(t, http.StatusBadRequest, status)
			assert.Empty(t, h.hr.calls(), "인사를 부르지 않는다")
			assert.Equal(t, testHRKey, h.key(t))
			assert.NotContains(t, body, state)
			assert.NotContains(t, body, "code-1")
		})
	}

	t.Run("code 나 state 가 없다", func(t *testing.T) {
		state, err := h.th.App.CreateHRState(h.userID)
		require.NoError(t, err)
		status, _, _ := h.callback(t, "", state)
		assert.Equal(t, http.StatusBadRequest, status)
		status, _, _ = h.callback(t, "code-1", "")
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Empty(t, h.hr.calls())
	})
}

func TestHRCallbackKeepsKeyOnFailure(t *testing.T) {
	for _, tc := range []struct {
		name string
		resp func(w http.ResponseWriter)
	}{
		{"401 unlinked", jsonResp(http.StatusUnauthorized, `{"error":"unlinked"}`)},
		{"400 몸 꼴 오류", jsonResp(http.StatusBadRequest, `{"error":"bad_request"}`)},
		{"403", jsonResp(http.StatusForbidden, ``)},
		{"500", jsonResp(http.StatusInternalServerError, ``)},
		{"200 이지만 열쇠가 비었다", jsonResp(http.StatusOK, `{"linkKey":""}`)},
		{"200 이지만 열쇠가 공백뿐", jsonResp(http.StatusOK, `{"linkKey":"   "}`)},
		{"200 이지만 열쇠에 제어 문자", jsonResp(http.StatusOK, `{"linkKey":"bad\u0000key"}`)},
		{"200 이지만 몸이 64KiB 를 넘는다", jsonResp(http.StatusOK, `{"linkKey":"new-link-key"}`+strings.Repeat(" ", 64<<10))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := setupHR(t)
			h.setKey(t, testHRKey)
			h.hr.set(tc.resp, nil)
			state, err := h.th.App.CreateHRState(h.userID)
			require.NoError(t, err)

			status, _, body := h.callback(t, "code-1", state)
			assert.Equal(t, http.StatusBadGateway, status)
			assert.Equal(t, testHRKey, h.key(t), "있던 열쇠는 남는다")
			assertNoSecrets(t, body)
			assert.NotContains(t, body, state)
			assert.NotContains(t, body, "code-1")
		})
	}
}

func TestHRKeyNotExposed(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)

	u := h.th.BasicUser
	ids := `["` + u.Id + `"]`
	search := `{"term":"` + u.Username + `"}`
	// 본인 · 다른 사용자(BasicUser2) · 시스템 관리자 세션으로, 한 명 조회와 여러 명 조회를 모두 본다.
	for _, who := range []struct {
		name   string
		client *model.Client4
	}{{"본인", h.th.Client}, {"다른 사용자", h.th.CreateClient()}, {"시스템 관리자", h.th.SystemAdminClient}} {
		if who.name == "다른 사용자" {
			_, _, err := who.client.Login(context.Background(), h.th.BasicUser2.Email, h.th.BasicUser2.Password)
			require.NoError(t, err)
		}
		for _, r := range []struct{ method, path, body string }{
			{http.MethodGet, "/users/me", ""},
			{http.MethodGet, "/users/" + u.Id, ""},
			{http.MethodGet, "/users/username/" + u.Username, ""},
			{http.MethodGet, "/users?per_page=200", ""},
			{http.MethodPost, "/users/ids", ids},
			{http.MethodPost, "/users/search", search},
			{http.MethodGet, "/users/me/preferences", ""},
			{http.MethodGet, "/config/client?format=old", ""},
			{http.MethodGet, "/system/ping?get_server_status=true", ""},
		} {
			name := who.name + " " + r.method + " " + r.path
			status, _, body := h.doAs(t, who.client, r.method, r.path, r.body)
			require.Equal(t, http.StatusOK, status, name)
			assert.NotContains(t, body, testHRKey, name)
			assert.NotContains(t, body, testHRSecret, name)
		}
	}
	// 시스템 관리자가 보는 전체 설정에도 비밀은 없다(환경값에서만 읽는다).
	status, _, body := h.doAs(t, h.th.SystemAdminClient, http.MethodGet, "/config", "")
	require.Equal(t, http.StatusOK, status)
	assert.NotContains(t, body, testHRSecret)
	assert.NotContains(t, body, testHRKey)
}

func TestHRCallbackRejectsOversizedKey(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)
	h.hr.set(jsonResp(http.StatusOK, `{"linkKey":"`+strings.Repeat("k", 1025)+`"}`), nil)
	state, err := h.th.App.CreateHRState(h.userID)
	require.NoError(t, err)

	status, _, _ := h.callback(t, "code-1", state)
	assert.Equal(t, http.StatusBadGateway, status, "열이 담지 못하는 열쇠는 500 이 아니라 502")
	assert.Equal(t, testHRKey, h.key(t))
}

func TestHRCallbackUserDeletedWhileWaiting(t *testing.T) {
	h := setupHR(t)
	user := h.th.CreateUser(t)
	h.th.LinkUserToTeam(t, user, h.th.BasicTeam)
	client := h.th.CreateClient()
	_, _, err := client.Login(context.Background(), user.Email, user.Password)
	require.NoError(t, err)

	state, err := h.th.App.CreateHRState(user.Id)
	require.NoError(t, err)
	deleted := make(chan *model.AppError, 1)
	h.hr.set(func(w http.ResponseWriter) {
		// 인사가 답하기 전에 관리자가 사용자를 영구 삭제한다. 결과는 시험 고루틴에서 본다.
		deleted <- h.th.App.PermanentDeleteUser(h.th.Context, user)
		jsonResp(http.StatusOK, `{"linkKey":"late-key"}`)(w)
	}, nil)

	req, err := http.NewRequest(http.MethodGet, client.APIURL+"/hr/callback?"+url.Values{"code": {"c"}, "state": {state}}.Encode(), nil)
	require.NoError(t, err)
	req.Header.Set(model.HeaderAuth, model.HeaderBearer+" "+client.AuthToken)
	resp, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	resp.Body.Close()

	require.Len(t, h.hr.calls(), 1, "인사 ② 까지 갔다")
	select {
	case appErr := <-deleted:
		require.Nil(t, appErr, "영구 삭제가 끝났다")
	default:
		require.Fail(t, "인사 응답 전에 영구 삭제가 실행되지 않았다")
	}
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, string(body), "app.hr_integration.inactive_user.app_error")

	k, err := h.th.App.GetHRLinkKey(user.Id)
	require.NoError(t, err)
	assert.Equal(t, "", k, "지워진 사용자의 열쇠가 다시 생기지 않는다")
}

func TestHROpenStaleUnlinkedKeepsNewKey(t *testing.T) {
	h := setupHR(t)
	h.setKey(t, testHRKey)
	saved := make(chan error, 1)
	h.hr.set(nil, func(w http.ResponseWriter) {
		// 열쇠 A 로 입장권을 묻는 사이 다른 탭의 callback 이 새 열쇠 B 를 저장했다. 결과는 시험 고루틴에서 본다.
		saved <- h.th.App.SaveHRLinkKey(h.th.Context, h.userID, "newer-link-key")
		jsonResp(http.StatusUnauthorized, `{"error":"unlinked"}`)(w)
	})

	status, u, _ := h.open(t)
	select {
	case err := <-saved:
		require.NoError(t, err)
	default:
		require.Fail(t, "인사 응답 전에 새 열쇠를 저장하지 않았다")
	}
	require.Equal(t, http.StatusOK, status)
	h.stateFromLoginURL(t, u)
	assert.Equal(t, "newer-link-key", h.key(t), "인사에 보낸 열쇠와 다른 새 열쇠는 지우지 않는다")
}

func TestHRAudit(t *testing.T) {
	logFile, err := os.CreateTemp("", "hr_audit.log")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, logFile.Close())
		require.NoError(t, os.Remove(logFile.Name()))
	})
	t.Setenv(model.HRSharedSecretEnv, testHRSecret)
	th := SetupWithServerOptionsAndConfig(t, nil, func(cfg *model.Config) {
		cfg.ExperimentalAuditSettings.FileEnabled = new(true)
		cfg.ExperimentalAuditSettings.FileName = new(logFile.Name())
	}).InitBasic(t)
	th.App.Srv().SetLicense(model.NewTestLicenseSKU(model.LicenseShortSkuEnterpriseAdvanced))
	t.Cleanup(func() { th.RemoveLicense(t) })
	h := setupHRWith(t, th)

	_, u, _ := h.open(t)
	state := h.stateFromLoginURL(t, u)
	status, _, _ := h.callback(t, "code-secret-1", state)
	require.Equal(t, http.StatusFound, status)
	status, _, _ = h.open(t)
	require.Equal(t, http.StatusOK, status)
	h.hr.set(nil, jsonResp(http.StatusForbidden, `{"error":"forbidden"}`))
	status, _, _ = h.open(t)
	require.Equal(t, http.StatusBadGateway, status, "실패 기록에도 값이 없는지 본다")

	require.NoError(t, th.Server.Audit.Flush())
	require.NoError(t, logFile.Sync())
	data, err := io.ReadAll(logFile)
	require.NoError(t, err)

	var modes []any
	failures := 0
	for line := range strings.SplitSeq(string(data), "\n") {
		e := FindAuditEntry(line, model.AuditEventOpenHR, h.userID)
		switch {
		case e == nil:
		case e.Status == model.AuditStatusSuccess:
			modes = append(modes, e.Parameters["mode"])
		case e.Status == model.AuditStatusFail:
			failures++
		}
	}
	assert.Equal(t, []any{"login", "ticket"}, modes, "처음은 로그인, 연결 뒤에는 입장권")
	assert.Equal(t, 1, failures, "인사가 거절한 열기도 실패로 남는다")

	link := FindAuditEntry(string(data), model.AuditEventLinkHR, h.userID)
	require.NotNil(t, link, "linkHR 감사 기록")
	assert.Equal(t, model.AuditStatusSuccess, link.Status)

	for _, secret := range []string{testHRSecret, "new-link-key", "ticket-abc", state, "code-secret-1"} {
		assert.NotContains(t, string(data), secret, "감사 기록에 비밀 · 열쇠 · 입장권 · state · 코드가 없다")
	}
}

// setHRRequestTimeout 은 인사 호출 제한 시간을 잠시 줄인다. 되돌리는 함수를 돌려준다.
func setHRRequestTimeout(d time.Duration) func() {
	old := hrRequestTimeout
	hrRequestTimeout = d
	return func() { hrRequestTimeout = old }
}
