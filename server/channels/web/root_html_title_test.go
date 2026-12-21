// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package web

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
)

// okrbest: root() in static.go swaps the <title> holding the escaped default site name for
// the configured name and Open Graph tags. If root.html and TeamSettingsDefaultSiteName drift
// apart, nothing fails and the swap silently stops (specs/035-otalk-rebrand-assets, research R5).
func TestRootHTMLTitleMatchesDefaultSiteName(t *testing.T) {
	// TestMain moves the working directory to a resource copy, so resolve from this file.
	_, self, _, ok := runtime.Caller(0)
	require.True(t, ok)
	contents, err := os.ReadFile(filepath.Join(filepath.Dir(self), "..", "..", "..", "webapp", "channels", "src", "root.html"))
	require.NoError(t, err)

	title := fmt.Sprintf("<title>%s</title>", html.EscapeString(model.TeamSettingsDefaultSiteName))
	require.Equal(t, 1, bytes.Count(contents, []byte(title)),
		"webapp/channels/src/root.html must contain %s exactly once", title)
}
