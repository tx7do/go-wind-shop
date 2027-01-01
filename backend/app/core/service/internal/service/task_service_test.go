package service

import (
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/pkg/task"
)

type fakeTaskScheduler struct {
	types      []string
	newTasks   int
	periodic   int
	waitResult int
	removed    int
	removedAll int
}

func (f *fakeTaskScheduler) TaskTypeExists(string) bool     { return true }
func (f *fakeTaskScheduler) GetRegisteredTaskTypes() []string { return f.types }
func (f *fakeTaskScheduler) NewTask(string, any, ...asynq.Option) error {
	f.newTasks++
	return nil
}
func (f *fakeTaskScheduler) NewWaitResultTask(string, any, ...asynq.Option) error {
	f.waitResult++
	return nil
}
func (f *fakeTaskScheduler) NewPeriodicTask(string, string, any, ...asynq.Option) (string, error) {
	f.periodic++
	return "p1", nil
}
func (f *fakeTaskScheduler) RemovePeriodicTask(string) error { f.removed++; return nil }
func (f *fakeTaskScheduler) RemoveAllPeriodicTask()          { f.removedAll++ }

func TestTaskService_CRUDAndScheduler(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	taskRepo := data.NewTaskRepo(bCtx, env.entClient)
	userRepo := newTestUserRepo(bCtx, env)
	svc := NewTaskService(bCtx, taskRepo, userRepo)
	sched := &fakeTaskScheduler{types: []string{"backup"}}
	svc.RegisterTaskScheduler(sched)

	_, err := svc.Create(env.ctx, &taskV1.CreateTaskRequest{})
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, &taskV1.UpdateTaskRequest{})
	assert.Error(t, err)

	types, err := svc.ListTaskTypeName(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, []string{"backup"}, types.GetTypeNames())

	// Create periodic task
	_, err = svc.Create(env.ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:        taskV1.Task_PERIODIC.Enum(),
			TypeName:    trans.Ptr("backup"),
			CronSpec:    trans.Ptr("0 * * * *"),
			Enable:      trans.Ptr(true),
			TaskPayload: trans.Ptr(`{"name":"daily"}`),
			TaskOptions: &taskV1.TaskOption{
				MaxRetry:  trans.Ptr(uint32(3)),
				Timeout:   durationpb.New(time.Minute),
				Deadline:  timestamppb.New(time.Now().Add(time.Hour)),
				ProcessIn: durationpb.New(time.Second),
				ProcessAt: timestamppb.New(time.Now().Add(time.Minute)),
				UniqueTtl: durationpb.New(time.Minute),
				Retention: durationpb.New(time.Hour),
				Group:     trans.Ptr("default"),
				TaskId:    trans.Ptr("t-1"),
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, sched.periodic)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	tid := listResp.GetItems()[0].GetId()

	got, err := svc.Get(env.ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: tid}})
	require.NoError(t, err)
	assert.Equal(t, "backup", got.GetTypeName())

	// Update
	_, err = svc.Update(env.ctx, &taskV1.UpdateTaskRequest{
		Id: tid,
		Data: &taskV1.Task{
			Id:       trans.Ptr(tid),
			Type:     taskV1.Task_PERIODIC.Enum(),
			TypeName: trans.Ptr("backup"),
			CronSpec: trans.Ptr("*/30 * * * *"),
			Enable:   trans.Ptr(true),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"cron_spec"}},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, sched.removed)

	// ControlTask: Start / Stop / Restart (requires tenant scope)
	uCtx := newUserCtx(1, 0)
	_, err = svc.ControlTask(uCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Restart})
	if err == nil {
		_, _ = svc.ControlTask(uCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Stop})
		_, _ = svc.ControlTask(uCtx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Start})
	}

	// StartAll / StopAll / RestartAll
	_, err = svc.StartAllTask(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.StopAllTask(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.RestartAllTask(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// AsyncBackup & Enqueue helpers
	require.NoError(t, svc.AsyncBackup("backup", &task.BackupTaskData{Name: "test"}))
	assert.Error(t, svc.EnqueueSearchReindex(nil))
	require.NoError(t, svc.EnqueueSearchReindex(&task.SearchReindexPayload{Entity: "product", ID: 1, Op: "index"}))
	require.NoError(t, svc.EnqueueAiDocReindex(5))

	// Delay / WaitResult start
	require.NoError(t, svc.startTask(&taskV1.Task{Type: taskV1.Task_DELAY.Enum(), TypeName: trans.Ptr("d1"), Enable: trans.Ptr(true)}))
	require.NoError(t, svc.startTask(&taskV1.Task{Type: taskV1.Task_WAIT_RESULT.Enum(), TypeName: trans.Ptr("w1"), Enable: trans.Ptr(true)}))
	assert.Error(t, svc.startTask(nil))
	assert.Error(t, svc.stopTask(nil))

	// Delete
	_, err = svc.Delete(env.ctx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: tid}})
	require.NoError(t, err)
}
