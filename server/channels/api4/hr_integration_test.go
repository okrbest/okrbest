// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"context"
	"testing"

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
