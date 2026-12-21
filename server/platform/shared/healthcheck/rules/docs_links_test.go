// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// okrbest: health dashboard "Learn more" links do not open the upstream site; outside technical
// docs such as PostgreSQL's are fine
// (specs/036-otalk-links-en-brand, spec-docs/rebrand-followups.md item 1).

package rules

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/v8/platform/shared/healthcheck"
)

func TestBuiltinRuleDocsURLsOpenOtalkDocs(t *testing.T) {
	for _, rule := range healthcheck.Builtin().Rules() {
		if rule.DocsURL == "" {
			continue
		}
		u, err := url.Parse(rule.DocsURL)
		require.NoError(t, err, rule.Code)
		upstream := u.Host == "mattermost.com" || strings.HasSuffix(u.Host, ".mattermost.com")
		assert.False(t, upstream, "%s links to %s", rule.Code, rule.DocsURL)
	}
}
