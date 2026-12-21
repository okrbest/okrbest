// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: O'talk 브랜드가 실제로 발송되는 메일에 들어가는지 검사한다
// (specs/035-otalk-rebrand-assets, US1).

package email

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/v8/platform/shared/mail"
)

func receiveOnlyEmail(t *testing.T, to string) mail.JSONMessageInbucket {
	t.Helper()
	var box mail.JSONMessageHeaderInbucket
	err := mail.RetryInbucket(5, func() error {
		var err error
		box, err = mail.GetMailBox(to)
		return err
	})
	require.NoError(t, err, "no email was received")
	require.Len(t, box, 1)
	msg, err := mail.GetMessageFromMailbox(to, box[0].ID)
	require.NoError(t, err)
	return msg
}

// The logo URL carries a version so mail clients and image proxies that cached the upstream
// logo under the same path fetch the O'talk one (Cache-Control is a year).
var versionedLogo = regexp.MustCompile(`logo_email_dark\.png\?v=otalk`)

var otalkLogoAlt = regexp.MustCompile(`<img[^>]*alt="O(&#39;|'|&#x27;)talk"[^>]*logo_email_dark\.png|<img[^>]*logo_email_dark\.png[^>]*alt="O(&#39;|'|&#x27;)talk"`)

func TestOtalkBrandingInPasswordResetEmail(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	th.ConfigureInbucketMail(t)

	for _, locale := range []string{"ko", "en"} {
		t.Run(locale, func(t *testing.T) {
			to := strings.ToLower(model.NewId()) + "@example.com"
			require.NoError(t, mail.DeleteMailBox(to))

			token := model.NewToken(model.TokenTypePasswordRecovery, "{}")
			sent, err := th.service.SendPasswordResetEmail(to, token, locale, "http://testserver")
			require.NoError(t, err)
			require.True(t, sent)

			body := receiveOnlyEmail(t, to).Body.HTML
			require.NotContains(t, body, "Mattermost, Inc.", "footer still carries the upstream company")
			require.NotContains(t, body, "Geng Road", "footer still carries the upstream address")
			require.Contains(t, body, "OKR Best Inc.", "footer lacks the O'talk copyright holder")
			require.Regexp(t, otalkLogoAlt, body, "logo image lacks the O'talk alt text")
			require.Regexp(t, versionedLogo, body, "logo URL is not versioned past the upstream cache")
		})
	}
}

func TestOtalkSupportAddressInEmailChangeVerifyEmail(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	th.ConfigureInbucketMail(t)
	th.UpdateConfig(t, func(cfg *model.Config) {
		*cfg.SupportSettings.SupportEmail = "support@okr.best"
	})

	to := strings.ToLower(model.NewId()) + "@example.com"
	require.NoError(t, mail.DeleteMailBox(to))

	require.NoError(t, th.service.SendEmailChangeVerifyEmail(to, "ko", "http://testserver", "token"))

	body := receiveOnlyEmail(t, to).Body.HTML
	require.NotContains(t, body, "feedback@mattermost.com")
	require.Contains(t, body, "support@okr.best")
}

func TestOtalkBrandingInInviteEmail(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	th.ConfigureInbucketMail(t)

	to := strings.ToLower(model.NewId()) + "@example.com"
	require.NoError(t, mail.DeleteMailBox(to))

	err := th.service.SendInviteEmails(th.Context, InviteEmailData{
		Team:         th.BasicTeam,
		SenderName:   "test-user",
		SenderUserID: th.BasicUser.Id,
		Invites:      []string{to},
		SiteURL:      "http://testserver",
	})
	require.NoError(t, err)

	body := receiveOnlyEmail(t, to).Body.HTML
	require.NotContains(t, body, "mattermost.com", "the invite still links to the upstream site")
	require.Contains(t, body, `href="https://okr.best/"`, "the learn-more link should open the O'talk site")
	require.Regexp(t, versionedLogo, body)
}

// With no app download link configured, the cloud welcome email falls back to the O'talk
// default instead of the upstream download page (specs/036-otalk-links-en-brand, US1).
func TestOtalkAppDownloadFallbackInCloudWelcomeEmail(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	th.ConfigureInbucketMail(t)
	th.UpdateConfig(t, func(cfg *model.Config) {
		*cfg.NativeAppSettings.AppDownloadLink = ""
	})

	to := strings.ToLower(model.NewId()) + "@example.com"
	require.NoError(t, mail.DeleteMailBox(to))

	require.NoError(t, th.service.SendCloudWelcomeEmail(to, "en", "inviteID", "SomeName", "example.com", "https://example.com"))

	body := receiveOnlyEmail(t, to).Body.HTML
	require.NotContains(t, body, "mattermost.com/pl/download-apps", "the apps link still opens the upstream download page")
	require.Contains(t, body, `href="`+model.NativeappSettingsDefaultAppDownloadLink+`"`)
}
