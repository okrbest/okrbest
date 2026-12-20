// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"os"
	"strings"
)

// HRSharedSecretEnv 는 인사 서버와 나눠 가진 비밀을 담은 환경값 이름이다.
// MM 으로 시작하면 server/config/environment.go 가 설정 덮어쓰기로 가져가므로 쓰지 않는다.
const HRSharedSecretEnv = "OKRBEST_HR_SHARED_SECRET"

// HRSharedSecret 은 서버 간 비밀을 읽는다. 앞뒤 공백을 지운 값이 비면 없음이다.
func HRSharedSecret() string {
	return strings.TrimSpace(os.Getenv(HRSharedSecretEnv))
}

// IsReady 는 켜짐 · 주소 있음 · 비밀 있음이 모두 갖춰졌는지 본다.
func (s *HRIntegrationSettings) IsReady() bool {
	return s.Enable != nil && *s.Enable &&
		s.SiteURL != nil && *s.SiteURL != "" &&
		HRSharedSecret() != ""
}

// HRLinkSystemKey 는 사용자별 연결 열쇠를 두는 Systems 표의 이름이다.
func HRLinkSystemKey(userID string) string {
	return "HRLink_" + userID
}
