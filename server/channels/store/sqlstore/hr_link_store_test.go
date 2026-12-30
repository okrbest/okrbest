// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
	"github.com/mattermost/mattermost/server/v8/channels/store/storetest"
)

func TestHRLinkStore(t *testing.T) {
	StoreTest(t, storetest.TestHRLinkStore)
}

func TestMigration000250(t *testing.T) {
	settings, err := makeSqlSettings(model.DatabaseDriverPostgres)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	store, err := New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(store.Close)

	requireTable := func(want bool) {
		t.Helper()
		exists, existsErr := store.tableExists("hrlinks")
		require.NoError(t, existsErr)
		assert.Equal(t, want, exists)
	}
	requireTable(true)

	_, err = store.GetMaster().ExecNoTimeout(readMigrationSQL(t, "000250_create_hrlinks.down.sql"))
	require.NoError(t, err)
	requireTable(false)

	// 두 번 돌려도 안전하다.
	for range 2 {
		_, err = store.GetMaster().ExecNoTimeout(readMigrationSQL(t, "000250_create_hrlinks.up.sql"))
		require.NoError(t, err)
		requireTable(true)
	}
}
