// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHRIntegrationSettingsSetDefaults(t *testing.T) {
	s := HRIntegrationSettings{}
	s.SetDefaults()

	assert.False(t, *s.Enable)
	assert.Equal(t, "", *s.SiteURL)
}

func TestHRIntegrationSettingsIsValid(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enable  bool
		siteURL string
		wantErr bool
	}{
		{name: "꺼져 있으면 주소를 보지 않는다", enable: false, siteURL: "http://hr.example.com/garbage?x", wantErr: false},
		{name: "켜져 있는데 주소가 비었다", enable: true, siteURL: "", wantErr: true},
		{name: "https 원점", enable: true, siteURL: "https://hr.example.com", wantErr: false},
		{name: "https 원점과 포트", enable: true, siteURL: "https://hr.example.com:8443", wantErr: false},
		{name: "https 원점 끝의 빗금", enable: true, siteURL: "https://hr.example.com/", wantErr: false},
		{name: "http 운영 주소", enable: true, siteURL: "http://hr.example.com", wantErr: true},
		{name: "http localhost", enable: true, siteURL: "http://localhost:3743", wantErr: false},
		{name: "http 127.0.0.1", enable: true, siteURL: "http://127.0.0.1:3743", wantErr: false},
		{name: "http localhost 로 시작하는 다른 호스트", enable: true, siteURL: "http://localhost.evil.com", wantErr: true},
		{name: "경로가 있다", enable: true, siteURL: "https://hr.example.com/org", wantErr: true},
		{name: "쿼리가 있다", enable: true, siteURL: "https://hr.example.com?x=1", wantErr: true},
		{name: "조각이 있다", enable: true, siteURL: "https://hr.example.com#x", wantErr: true},
		{name: "사용자 정보가 있다", enable: true, siteURL: "https://u:p@hr.example.com", wantErr: true},
		{name: "다른 scheme", enable: true, siteURL: "ftp://hr.example.com", wantErr: true},
		{name: "호스트가 없다", enable: true, siteURL: "https://", wantErr: true},
		{name: "포트만 있고 호스트 이름이 없다", enable: true, siteURL: "https://:8443", wantErr: true},
		{name: "포트 상한", enable: true, siteURL: "https://hr.example.com:65535", wantErr: false},
		{name: "https 포트가 범위를 넘는다", enable: true, siteURL: "https://hr.example.com:65536", wantErr: true},
		{name: "http localhost 포트가 범위를 넘는다", enable: true, siteURL: "http://localhost:99999", wantErr: true},
		{name: "주소가 아니다", enable: true, siteURL: "hr.example.com", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &HRIntegrationSettings{Enable: &tc.enable, SiteURL: &tc.siteURL}
			appErr := s.isValid()
			if tc.wantErr {
				require.NotNil(t, appErr)
				assert.Equal(t, "model.config.is_valid.hr_integration.site_url.app_error", appErr.Id)
			} else {
				assert.Nil(t, appErr)
			}
		})
	}
}

func TestConfigIsValidChecksHRIntegration(t *testing.T) {
	cfg := Config{}
	cfg.SetDefaults()
	require.Nil(t, cfg.IsValid())

	*cfg.HRIntegrationSettings.Enable = true
	*cfg.HRIntegrationSettings.SiteURL = "http://hr.example.com"
	appErr := cfg.IsValid()
	require.NotNil(t, appErr)
	assert.Equal(t, "model.config.is_valid.hr_integration.site_url.app_error", appErr.Id)
}

func TestHRSharedSecret(t *testing.T) {
	assert.False(t, strings.HasPrefix(HRSharedSecretEnv, "MM"), "MM 으로 시작하면 설정 덮어쓰기로 빨려 들어간다")

	t.Setenv(HRSharedSecretEnv, "")
	assert.Equal(t, "", HRSharedSecret())

	t.Setenv(HRSharedSecretEnv, "   ")
	assert.Equal(t, "", HRSharedSecret())

	t.Setenv(HRSharedSecretEnv, " s3cret ")
	assert.Equal(t, "s3cret", HRSharedSecret())
}

func TestHRIntegrationSettingsIsReady(t *testing.T) {
	ready := func(enable bool, siteURL, secret string) bool {
		t.Setenv(HRSharedSecretEnv, secret)
		s := &HRIntegrationSettings{Enable: &enable, SiteURL: &siteURL}
		return s.IsReady()
	}

	assert.False(t, ready(false, "https://hr.example.com", "s3cret"), "꺼짐")
	assert.False(t, ready(true, "", "s3cret"), "주소 없음")
	assert.False(t, ready(true, "https://hr.example.com", ""), "비밀 없음")
	assert.False(t, ready(true, "https://hr.example.com", "  "), "공백 비밀")
	assert.True(t, ready(true, "https://hr.example.com", "s3cret"), "모두 갖춤")

	var unset HRIntegrationSettings
	assert.False(t, unset.IsReady(), "기본값을 채우기 전")
}

func TestHRLinkJSONOmitsKey(t *testing.T) {
	b, err := json.Marshal(HRLink{UserId: "user", LinkKey: "secret-link-key"})
	require.NoError(t, err)
	assert.Contains(t, string(b), "user")
	assert.NotContains(t, string(b), "secret-link-key")
}
