package service

import (
	"testing"

	"inspection/internal/config"
	"inspection/internal/model"
	"inspection/internal/store"
	"inspection/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestEquipmentTransition(t *testing.T) {
	s := newTestService()
	e, _ := s.CreateEquipment(model.Equipment{Code: "EQ-001", Name: "空压机"})

	e, err := s.TransitionEquipment(e.ID, model.EquipmentMaintenance)
	if err != nil || e.Status != model.EquipmentMaintenance {
		t.Fatalf("transition to maintenance: %v", err)
	}
	e, err = s.TransitionEquipment(e.ID, model.EquipmentRunning)
	if err != nil || e.Status != model.EquipmentRunning {
		t.Fatalf("transition back to running: %v", err)
	}
	e, _ = s.TransitionEquipment(e.ID, model.EquipmentScrapped)
	if _, err := s.TransitionEquipment(e.ID, model.EquipmentRunning); err == nil {
		t.Fatalf("expect error transitioning from scrapped")
	}
}

func TestFullInspectionFlow(t *testing.T) {
	s := newTestService()

	// 设备 + 巡检点
	e, _ := s.CreateEquipment(model.Equipment{Code: "EQ-001", Name: "空压机"})
	p1, _ := s.CreateInspectionPoint(model.InspectionPoint{Name: "压力表", EquipmentID: e.ID, Method: "目视"})
	p2, _ := s.CreateInspectionPoint(model.InspectionPoint{Name: "阀门", EquipmentID: e.ID, Method: "手动"})

	// 路线
	route, err := s.CreateRoute(model.Route{Name: "A线", PointIDs: []string{p1.ID, p2.ID}, Assignee: "张三"})
	if err != nil {
		t.Fatalf("create route: %v", err)
	}

	// 任务（继承路线巡检员）
	task, err := s.CreateTask(model.Task{RouteID: route.ID})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if task.Assignee != "张三" {
		t.Fatalf("expect assignee inherited, got %s", task.Assignee)
	}

	// 未开始不能记录结果
	if _, err := s.CreateResult(model.Result{TaskID: task.ID, PointID: p1.ID}); err == nil {
		t.Fatalf("expect error recording result before start")
	}

	// 开始 -> 记录结果 -> 完成
	task, _ = s.StartTask(task.ID)
	res, err := s.CreateResult(model.Result{TaskID: task.ID, PointID: p1.ID, Status: model.ResultAbnormal, Value: "0.8MPa"})
	if err != nil {
		t.Fatalf("create result: %v", err)
	}
	if res.Status != model.ResultAbnormal {
		t.Fatalf("expect abnormal result")
	}

	// 登记缺陷并解决
	d, err := s.CreateDefect(model.Defect{TaskID: task.ID, EquipmentID: e.ID, Description: "压力异常", Severity: model.SeverityHigh})
	if err != nil || d.Status != model.DefectOpen {
		t.Fatalf("create defect: %v", err)
	}
	d, _ = s.StartRepair(d.ID)
	d, err = s.ResolveDefect(d.ID)
	if err != nil || d.Status != model.DefectResolved {
		t.Fatalf("resolve defect: %v", err)
	}

	if _, err := s.CompleteTask(task.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
}

func TestRouteValidation(t *testing.T) {
	s := newTestService()
	// 引用不存在的巡检点应失败
	if _, err := s.CreateRoute(model.Route{Name: "B线", PointIDs: []string{"missing"}}); err == nil {
		t.Fatalf("expect error for missing point")
	}
	// 归档路线后无法创建任务
	p, _ := s.CreateInspectionPoint(model.InspectionPoint{Name: "压力表", Method: "目视"})
	route, _ := s.CreateRoute(model.Route{Name: "B线", PointIDs: []string{p.ID}})
	_, _ = s.ArchiveRoute(route.ID)
	if _, err := s.CreateTask(model.Task{RouteID: route.ID}); err == nil {
		t.Fatalf("expect error creating task on archived route")
	}
}

func TestOverview(t *testing.T) {
	s := newTestService()
	e, _ := s.CreateEquipment(model.Equipment{Code: "EQ-001", Name: "空压机", Category: "动力设备"})
	p, _ := s.CreateInspectionPoint(model.InspectionPoint{Name: "压力表", EquipmentID: e.ID, Method: "目视"})
	route, _ := s.CreateRoute(model.Route{Name: "A线", PointIDs: []string{p.ID}, Assignee: "张三"})
	task, _ := s.CreateTask(model.Task{RouteID: route.ID})
	_, _ = s.StartTask(task.ID)
	_, _ = s.CreateResult(model.Result{TaskID: task.ID, PointID: p.ID, Status: model.ResultAbnormal})

	ov, err := s.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if ov.TotalEquipments != 1 || ov.TotalTasks != 1 || ov.AbnormalResults != 1 {
		t.Fatalf("overview mismatch: %+v", ov)
	}
	if ov.AbnormalRate != 100 {
		t.Fatalf("expect 100%% abnormal rate, got %v", ov.AbnormalRate)
	}

	catStats, _ := s.CategoryStats()
	if len(catStats) != 1 || catStats[0].Category != "动力设备" {
		t.Fatalf("category stats mismatch: %+v", catStats)
	}
	assigneeStats, _ := s.AssigneeStats()
	if len(assigneeStats) != 1 || assigneeStats[0].Assignee != "张三" {
		t.Fatalf("assignee stats mismatch: %+v", assigneeStats)
	}
}
