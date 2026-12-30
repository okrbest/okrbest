// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"

	"github.com/lib/pq"
	sq "github.com/mattermost/squirrel"
	"github.com/pkg/errors"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/v8/channels/store"
)

// SqlHRLinkStore 의 오류에는 연결 열쇠를 싣지 않는다.
type SqlHRLinkStore struct {
	*SqlStore
}

func newSqlHRLinkStore(sqlStore *SqlStore) store.HRLinkStore {
	return &SqlHRLinkStore{SqlStore: sqlStore}
}

// Get 은 주 DB 에서 읽는다. 방금 연결한 사용자가 복제 지연 때문에 다시 로그인하지 않게 한다.
func (s *SqlHRLinkStore) Get(userID string) (*model.HRLink, error) {
	query := s.getQueryBuilder().
		Select("UserId", "LinkKey", "CreateAt", "UpdateAt").
		From("HRLinks").
		Where(sq.Eq{"UserId": userID})

	var link model.HRLink
	if err := s.GetMaster().GetBuilder(&link, query); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.NewErrNotFound("HRLink", userID)
		}
		return nil, errors.Wrapf(err, "failed to get HRLink with userId=%s", userID)
	}
	return &link, nil
}

// Upsert 는 연결을 저장한다. 이미 있으면 열쇠와 UpdateAt 만 바꾸고 CreateAt 은 남긴다. UpdateAt 은 뒤로 가지 않는다.
// 사용자 행이 없으면 ErrNotFound 를 돌려준다.
func (s *SqlHRLinkStore) Upsert(link *model.HRLink) error {
	query := s.getQueryBuilder().
		Insert("HRLinks").
		Columns("UserId", "LinkKey", "CreateAt", "UpdateAt").
		Values(link.UserId, link.LinkKey, link.CreateAt, link.UpdateAt).
		Suffix("ON CONFLICT (UserId) DO UPDATE SET LinkKey = EXCLUDED.LinkKey, UpdateAt = GREATEST(HRLinks.UpdateAt, EXCLUDED.UpdateAt)")

	if _, err := s.GetMaster().ExecBuilder(query); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == PGForeignKeyViolationErrorCode {
			return store.NewErrNotFound("User", link.UserId).Wrap(err)
		}
		return errors.Wrapf(err, "failed to upsert HRLink with userId=%s", link.UserId)
	}
	return nil
}

// Delete 는 연결을 지운다. 없어도 오류가 아니다.
func (s *SqlHRLinkStore) Delete(userID string) error {
	query := s.getQueryBuilder().Delete("HRLinks").Where(sq.Eq{"UserId": userID})
	if _, err := s.GetMaster().ExecBuilder(query); err != nil {
		return errors.Wrapf(err, "failed to delete HRLink with userId=%s", userID)
	}
	return nil
}

// DeleteIfMatches 는 저장된 열쇠가 linkKey 와 같을 때만 지우고, 지웠는지 돌려준다.
// 비교와 삭제가 한 문장이라 그 사이 저장된 새 열쇠를 지우지 않는다.
func (s *SqlHRLinkStore) DeleteIfMatches(userID, linkKey string) (bool, error) {
	query := s.getQueryBuilder().Delete("HRLinks").Where(sq.Eq{"UserId": userID, "LinkKey": linkKey})
	res, err := s.GetMaster().ExecBuilder(query)
	if err != nil {
		return false, errors.Wrapf(err, "failed to delete matching HRLink with userId=%s", userID)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, errors.Wrap(err, "failed to count deleted HRLinks")
	}
	return rows > 0, nil
}
