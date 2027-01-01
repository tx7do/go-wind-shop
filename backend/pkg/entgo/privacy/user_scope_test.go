package privacy

import (
	"context"
	"testing"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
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

type stubSetFieldMutation struct {
	ent.Mutation
	op     ent.Op
	fields map[string]any
}

func (m *stubSetFieldMutation) Op() ent.Op { return m.op }
func (m *stubSetFieldMutation) SetField(name string, value ent.Value) error {
	if m.fields == nil {
		m.fields = make(map[string]any)
	}
	m.fields[name] = value
	return nil
}

type stubBareMutation struct {
	ent.Mutation
	op ent.Op
}

func (m *stubBareMutation) Op() ent.Op { return m.op }

type customSelectorPred func(*sql.Selector)

type stubWhereQuery struct {
	ent.Query
	preds []func(*sql.Selector)
}

func (q *stubWhereQuery) Where(ps ...func(*sql.Selector)) {
	q.preds = append(q.preds, ps...)
}

type stubCustomWhereQuery struct {
	ent.Query
	preds []customSelectorPred
}

func (q *stubCustomWhereQuery) Where(ps ...customSelectorPred) {
	q.preds = append(q.preds, ps...)
}

type stubBadWhereQuery struct {
	ent.Query
}

func (q *stubBadWhereQuery) Where(a string) {}

type stubNonSelectorWhereQuery struct {
	ent.Query
}

func (q *stubNonSelectorWhereQuery) Where(ps ...string) {}

type stubNoWhereQuery struct {
	ent.Query
}

type stubWhereMutation struct {
	ent.Mutation
	op    ent.Op
	preds []func(*sql.Selector)
}

func (m *stubWhereMutation) Op() ent.Op { return m.op }
func (m *stubWhereMutation) Where(ps ...func(*sql.Selector)) {
	m.preds = append(m.preds, ps...)
}

type stubCustomWhereMutation struct {
	ent.Mutation
	op    ent.Op
	preds []customSelectorPred
}

func (m *stubCustomWhereMutation) Op() ent.Op { return m.op }
func (m *stubCustomWhereMutation) Where(ps ...customSelectorPred) {
	m.preds = append(m.preds, ps...)
}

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

	// User viewer injects WHERE column = uid on standard sql.Selector predicate
	userCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(42, 1, 0, "", 0))
	q := &stubWhereQuery{}
	assert.NoError(t, p.EvalQuery(userCtx, q))
	assert.Len(t, q.preds, 1)
	sel := sql.Select("*").From(sql.Table("orders"))
	q.preds[0](sel)
	queryStr, args := sel.Query()
	assert.Contains(t, queryStr, "`user_id` = ?")
	assert.Equal(t, []any{int64(42)}, args)

	// Custom column name and custom named predicate type
	customP := UserPrivacy{ColumnName: "recipient_user_id"}
	cq := &stubCustomWhereQuery{}
	assert.NoError(t, customP.EvalQuery(userCtx, cq))
	assert.Len(t, cq.preds, 1)
	sel2 := sql.Select("*").From(sql.Table("messages"))
	cq.preds[0](sel2)
	queryStr2, args2 := sel2.Query()
	assert.Contains(t, queryStr2, "`recipient_user_id` = ?")
	assert.Equal(t, []any{int64(42)}, args2)

	// Non-variadic, non-selector, or missing Where are safely skipped
	assert.NoError(t, p.EvalQuery(userCtx, &stubBadWhereQuery{}))
	assert.NoError(t, p.EvalQuery(userCtx, &stubNonSelectorWhereQuery{}))
	assert.NoError(t, p.EvalQuery(userCtx, &stubNoWhereQuery{}))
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

	// User viewer with uid=0 fails closed
	zeroCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(0, 1, 0, "", 0))
	err := p.EvalMutation(zeroCtx, &stubMutation{op: ent.OpCreate})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no user id")

	// Regular user viewer forces SetUserID(uid)
	userCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(42, 1, 0, "", 0))
	m2 := &stubMutation{op: ent.OpCreate, userID: 999}
	assert.NoError(t, p.EvalMutation(userCtx, m2))
	assert.Equal(t, int64(42), m2.userID)

	// Fallback to SetField when SetUserID is absent
	mField := &stubSetFieldMutation{op: ent.OpCreate}
	assert.NoError(t, p.EvalMutation(userCtx, mField))
	assert.Equal(t, int64(42), mField.fields["user_id"])

	// Non-user_id custom column skips Create overwrite
	custom := UserPrivacy{ColumnName: "recipient_user_id"}
	m3 := &stubMutation{op: ent.OpCreate, userID: 999}
	assert.NoError(t, custom.EvalMutation(userCtx, m3))
	assert.Equal(t, int64(999), m3.userID)
}

func TestUserPrivacy_EvalMutation_UpdateDelete(t *testing.T) {
	p := UserPrivacy{}
	userCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(42, 1, 0, "", 0))

	wm := &stubWhereMutation{op: ent.OpUpdate}
	assert.NoError(t, p.EvalMutation(userCtx, wm))
	assert.Len(t, wm.preds, 1)
	sel := sql.Select("*").From(sql.Table("orders"))
	wm.preds[0](sel)
	queryStr, args := sel.Query()
	assert.Contains(t, queryStr, "`user_id` = ?")
	assert.Equal(t, []any{int64(42)}, args)

	// Custom named predicate type on Delete
	cwm := &stubCustomWhereMutation{op: ent.OpDelete}
	assert.NoError(t, (UserPrivacy{ColumnName: "recipient_user_id"}).EvalMutation(userCtx, cwm))
	assert.Len(t, cwm.preds, 1)
	sel2 := sql.Select("*").From(sql.Table("messages"))
	cwm.preds[0](sel2)
	queryStr2, args2 := sel2.Query()
	assert.Contains(t, queryStr2, "`recipient_user_id` = ?")
	assert.Equal(t, []any{int64(42)}, args2)

	// Mutation without Where is safely skipped
	assert.NoError(t, p.EvalMutation(userCtx, &stubBareMutation{op: ent.OpUpdateOne}))
}
