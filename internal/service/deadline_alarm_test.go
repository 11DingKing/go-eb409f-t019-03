package service

import (
	"testing"
	"time"

	"microgrid-dispatch/internal/domain"
)

func alarmWithRef(alarms []domain.Alarm, refID string) *domain.Alarm {
	for i := range alarms {
		if alarms[i].RefID == refID {
			return &alarms[i]
		}
	}
	return nil
}

// Anomaly work orders must be closed within 24 hours of creation, so the
// closure alarm may only fire once that window has actually elapsed.
func TestClosureOverdueAlarmHonoursTwentyFourHourWindow(t *testing.T) {
	clk := newFakeClock()
	svc, _ := newTestService(t, clk)

	wo, err := svc.ReportAnomaly("CABIN-01", "voltage difference over limit")
	if err != nil {
		t.Fatalf("report anomaly: %v", err)
	}
	if err := svc.DispatchWorkOrder(wo.ID); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	refID := "close-overdue-" + wo.ID

	clk.advance(23 * time.Hour)
	svc.BackgroundTick()
	if a := alarmWithRef(svc.State().Alarms, refID); a != nil {
		t.Fatalf("closure alarm raised 23h after creation (%s: %s); the closure window is 24h", a.Severity, a.Message)
	}

	clk.advance(2 * time.Hour) // 25h after creation
	svc.BackgroundTick()
	a := alarmWithRef(svc.State().Alarms, refID)
	if a == nil {
		t.Fatal("expected a closure alarm 25h after creation")
	}
	if a.Severity != domain.AlarmSeverityCritical || a.Source != domain.AlarmSourceWorkOrder {
		t.Fatalf("closure alarm = %s/%s, want critical/work_order", a.Source, a.Severity)
	}
}

// Dispatching must happen within 4 hours; that alarm keeps its own boundary.
func TestDispatchOverdueAlarmHonoursFourHourWindow(t *testing.T) {
	clk := newFakeClock()
	svc, _ := newTestService(t, clk)

	wo, err := svc.ReportAnomaly("CABIN-03", "temperature high")
	if err != nil {
		t.Fatalf("report anomaly: %v", err)
	}
	refID := "dispatch-overdue-" + wo.ID

	clk.advance(3 * time.Hour)
	svc.BackgroundTick()
	if a := alarmWithRef(svc.State().Alarms, refID); a != nil {
		t.Fatalf("dispatch alarm raised 3h after creation (%s: %s); the dispatch window is 4h", a.Severity, a.Message)
	}

	clk.advance(2 * time.Hour) // 5h after creation
	svc.BackgroundTick()
	if a := alarmWithRef(svc.State().Alarms, refID); a == nil {
		t.Fatal("expected a dispatch alarm 5h after creation")
	}
}

// A work order closed inside its window must never produce a closure alarm.
func TestClosedWorkOrderRaisesNoClosureAlarm(t *testing.T) {
	clk := newFakeClock()
	svc, _ := newTestService(t, clk)

	wo, err := svc.ReportAnomaly("CABIN-04", "temperature high")
	if err != nil {
		t.Fatalf("report anomaly: %v", err)
	}
	if err := svc.DispatchWorkOrder(wo.ID); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	clk.advance(6 * time.Hour)
	if err := svc.CloseWorkOrder(wo.ID); err != nil {
		t.Fatalf("close: %v", err)
	}
	clk.advance(30 * time.Hour)
	svc.BackgroundTick()
	if a := alarmWithRef(svc.State().Alarms, "close-overdue-"+wo.ID); a != nil {
		t.Fatalf("closure alarm raised for an already closed work order (%s: %s)", a.Severity, a.Message)
	}
}
