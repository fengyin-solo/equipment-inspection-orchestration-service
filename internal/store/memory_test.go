package store

import (
	"testing"
	"time"

	"inspection/internal/model"
)

func TestEquipmentCRUD(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Equipment{ID: "e1", Code: "EQ-001", Name: "空压机", Status: model.EquipmentRunning, CreatedAt: time.Now()}

	if err := s.CreateEquipment(e); err != nil {
		t.Fatalf("create: %v", err)
	}
	dup := &model.Equipment{ID: "e2", Code: "EQ-001", Name: "空压机2", Status: model.EquipmentRunning}
	if err := s.CreateEquipment(dup); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}

	got, err := s.GetEquipment("e1")
	if err != nil || got.Code != "EQ-001" {
		t.Fatalf("get: %v", err)
	}
	if len(s.ListEquipments()) != 1 {
		t.Fatalf("list mismatch")
	}

	got.Name = "空压机A"
	if err := s.UpdateEquipment(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteEquipment("e1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetEquipment("e1"); err != ErrNotFound {
		t.Fatalf("expect not found")
	}
}

func TestInspectionPointList(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateInspectionPoint(&model.InspectionPoint{ID: "p1", EquipmentID: "e1", Name: "压力表"})
	_ = s.CreateInspectionPoint(&model.InspectionPoint{ID: "p2", EquipmentID: "e1", Name: "阀门"})
	_ = s.CreateInspectionPoint(&model.InspectionPoint{ID: "p3", EquipmentID: "e2", Name: "温度计"})

	if len(s.ListInspectionPoints("e1")) != 2 {
		t.Fatalf("list by equipment mismatch")
	}
	if len(s.ListInspectionPoints("")) != 3 {
		t.Fatalf("list all mismatch")
	}
}

func TestRouteConflict(t *testing.T) {
	s := NewMemoryStore()
	r1 := &model.Route{ID: "r1", Name: "A线", PointIDs: []string{"p1"}}
	if err := s.CreateRoute(r1); err != nil {
		t.Fatalf("create: %v", err)
	}
	r2 := &model.Route{ID: "r2", Name: "A线", PointIDs: []string{"p2"}}
	if err := s.CreateRoute(r2); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
}

func TestTaskAndDefect(t *testing.T) {
	s := NewMemoryStore()
	task := &model.Task{ID: "t1", RouteID: "r1", Status: model.TaskPending}
	if err := s.CreateTask(task); err != nil {
		t.Fatalf("create task: %v", err)
	}
	got, _ := s.GetTask("t1")
	got.Status = model.TaskInProgress
	if err := s.UpdateTask(got); err != nil {
		t.Fatalf("update task: %v", err)
	}

	d := &model.Defect{ID: "d1", TaskID: "t1", EquipmentID: "e1", Description: "漏油", Status: model.DefectOpen}
	if err := s.CreateDefect(d); err != nil {
		t.Fatalf("create defect: %v", err)
	}
	gotDefect, _ := s.GetDefect("d1")
	gotDefect.Status = model.DefectResolved
	if err := s.UpdateDefect(gotDefect); err != nil {
		t.Fatalf("update defect: %v", err)
	}
	if err := s.DeleteDefect("d1"); err != nil {
		t.Fatalf("delete defect: %v", err)
	}
}
