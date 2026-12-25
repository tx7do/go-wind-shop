package privacy

import (
	"context"
	"testing"

	"entgo.io/ent"
	"github.com/stretchr/testify/assert"

	"github.com/tx7do/go-crud/viewer"

	appViewer "go-wind-shop/pkg/entgo/viewer"
)

type stubMutation struct {
	ent.Mutation
	op     ent.Op
	userID int64
}

func (m *stubMutation) Op() ent.Op         { return m.op }
func (m *stubMutation) SetUserID(id int64) { m.userID = id }

func TestUserPrivacy_UserColumn(t *testing.T) {
	assert.Equal(t, "user_id", (UserPrivacy{}).userColumn())
	assert.Equal(t, "recipient_user_id", (UserPrivacy{ColumnName: "recipient_user_id"}).userColumn())
}

func TestUserPrivacy_EvalQuery(t *testing.T) {
	p := UserPrivacy{}

	// Missing viewer fails closed
	err := p.EvalQuery(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing ViewerContext")

	// System and platform viewers bypass user filtering
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	assert.NoError(t, p.EvalQuery(sysCtx, nil))

	// User viewer with uid=0 fails closed
	zeroCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(0, 1, 0, "", 0))
	err = p.EvalQuery(zeroCtx, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no user id")
}

func TestUserPrivacy_EvalMutation_Create(t *testing.T) {
	p := UserPrivacy{}

	// Missing viewer fails closed
	assert.Error(t, p.EvalMutation(context.Background(), &stubMutation{op: ent.OpCreate}))

	// System viewer bypasses
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	m := &stubMutation{op: ent.OpCreate, userID: 999}
	assert.NoError(t, p.EvalMutation(sysCtx, m))
	assert.Equal(t, int64(999), m.userID)

	// Regular user viewer forces SetUserID(uid)
	userCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(42, 1, 0, "", 0))
	m2 := &stubMutation{op: ent.OpCreate, userID: 999}
	assert.NoError(t, p.EvalMutation(userCtx, m2))
	assert.Equal(t, int64(42), m2.userID)

	// Non-user_id custom column skips Create overwrite
	custom := UserPrivacy{ColumnName: "recipient_user_id"}
	m3 := &stubMutation{op: ent.OpCreate, userID: 999}
	assert.NoError(t, custom.EvalMutation(userCtx, m3))
	assert.Equal(t, int64(999), m3.userID)
}
