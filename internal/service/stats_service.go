package service

import (
	"sort"

	"inspection/internal/model"
)

// InspectionOverview 设备巡检总览统计。
type InspectionOverview struct {
	TotalEquipments    int     `json:"total_equipments"`
	RunningEquipments  int     `json:"running_equipments"`
	IdleEquipments     int     `json:"idle_equipments"`
	MaintenanceEquip   int     `json:"maintenance_equipments"`
	ScrappedEquipments int     `json:"scrapped_equipments"`
	TotalPoints        int     `json:"total_points"`
	TotalRoutes        int     `json:"total_routes"`
	TotalTasks         int     `json:"total_tasks"`
	PendingTasks       int     `json:"pending_tasks"`
	InProgressTasks    int     `json:"in_progress_tasks"`
	CompletedTasks     int     `json:"completed_tasks"`
	TotalResults       int     `json:"total_results"`
	AbnormalResults    int     `json:"abnormal_results"`
	TotalDefects       int     `json:"total_defects"`
	OpenDefects        int     `json:"open_defects"`
	AbnormalRate       float64 `json:"abnormal_rate"`
}

// CategoryStat 设备分类维度统计。
type CategoryStat struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// SeverityStat 缺陷严重程度维度统计。
type SeverityStat struct {
	Severity string `json:"severity"`
	Count    int    `json:"count"`
}

// AssigneeStat 巡检员工作量统计。
type AssigneeStat struct {
	Assignee string `json:"assignee"`
	Total    int    `json:"total"`
	Done     int    `json:"done"`
}

// Overview 计算总览统计。
func (s *Service) Overview() (*InspectionOverview, error) {
	ov := &InspectionOverview{}
	for _, e := range s.store.ListEquipments() {
		ov.TotalEquipments++
		switch e.Status {
		case model.EquipmentRunning:
			ov.RunningEquipments++
		case model.EquipmentIdle:
			ov.IdleEquipments++
		case model.EquipmentMaintenance:
			ov.MaintenanceEquip++
		case model.EquipmentScrapped:
			ov.ScrappedEquipments++
		}
	}
	ov.TotalPoints = len(s.store.ListInspectionPoints(""))
	ov.TotalRoutes = len(s.store.ListRoutes())

	for _, t := range s.store.ListTasks() {
		ov.TotalTasks++
		switch t.Status {
		case model.TaskPending:
			ov.PendingTasks++
		case model.TaskInProgress:
			ov.InProgressTasks++
		case model.TaskCompleted:
			ov.CompletedTasks++
		}
	}

	for _, r := range s.store.ListResults("") {
		ov.TotalResults++
		if r.Status == model.ResultAbnormal {
			ov.AbnormalResults++
		}
	}
	for _, d := range s.store.ListDefects() {
		ov.TotalDefects++
		if d.Status == model.DefectOpen {
			ov.OpenDefects++
		}
	}
	if ov.TotalResults > 0 {
		ov.AbnormalRate = float64(ov.AbnormalResults) / float64(ov.TotalResults) * 100
	}
	return ov, nil
}

// CategoryStats 按分类统计设备数量。
func (s *Service) CategoryStats() ([]CategoryStat, error) {
	counter := map[string]int{}
	for _, e := range s.store.ListEquipments() {
		counter[e.Category]++
	}
	stats := make([]CategoryStat, 0, len(counter))
	for c, n := range counter {
		stats = append(stats, CategoryStat{Category: c, Count: n})
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Count > stats[j].Count })
	return stats, nil
}

// SeverityStats 按严重程度统计缺陷数量。
func (s *Service) SeverityStats() ([]SeverityStat, error) {
	counter := map[string]int{}
	for _, d := range s.store.ListDefects() {
		counter[d.Severity]++
	}
	stats := make([]SeverityStat, 0, len(counter))
	for sev, n := range counter {
		stats = append(stats, SeverityStat{Severity: sev, Count: n})
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Count > stats[j].Count })
	return stats, nil
}

// AssigneeStats 按巡检员统计任务工作量。
func (s *Service) AssigneeStats() ([]AssigneeStat, error) {
	aggregate := map[string]*AssigneeStat{}
	for _, t := range s.store.ListTasks() {
		st, ok := aggregate[t.Assignee]
		if !ok {
			st = &AssigneeStat{Assignee: t.Assignee}
			aggregate[t.Assignee] = st
		}
		st.Total++
		if t.Status == model.TaskCompleted {
			st.Done++
		}
	}
	stats := make([]AssigneeStat, 0, len(aggregate))
	for _, st := range aggregate {
		stats = append(stats, *st)
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Total > stats[j].Total })
	return stats, nil
}
