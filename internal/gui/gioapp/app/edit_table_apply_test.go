package app

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestExecuteAlterStatementsStopsAtFirstFailure(t *testing.T) {
	statements := []string{"ALTER 1", "ALTER 2", "ALTER 3"}
	wantErr := errors.New("ddl rejected")
	var executed []string
	completed, failed, err := executeAlterStatements(context.Background(), statements, func(_ context.Context, statement string) error {
		executed = append(executed, statement)
		if statement == "ALTER 2" { return wantErr }
		return nil
	})
	if completed != 1 || failed != "ALTER 2" || !errors.Is(err, wantErr) {
		t.Fatalf("unexpected result: completed=%d failed=%q err=%v", completed, failed, err)
	}
	if !reflect.DeepEqual(executed, []string{"ALTER 1", "ALTER 2"}) {
		t.Fatalf("execution did not stop at first failure: %#v", executed)
	}
}

func TestExecuteAlterStatementsHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	completed, failed, err := executeAlterStatements(ctx, []string{"ALTER 1"}, func(context.Context, string) error {
		called = true
		return nil
	})
	if completed != 0 || failed != "ALTER 1" || !errors.Is(err, context.Canceled) || called {
		t.Fatalf("unexpected canceled result: completed=%d failed=%q err=%v called=%v", completed, failed, err, called)
	}
}

func TestExecuteAlterStatementsCompletesInOrder(t *testing.T) {
	statements := []string{"ALTER 1", "ALTER 2"}
	var executed []string
	completed, failed, err := executeAlterStatements(context.Background(), statements, func(_ context.Context, statement string) error {
		executed = append(executed, statement)
		return nil
	})
	if completed != 2 || failed != "" || err != nil || !reflect.DeepEqual(executed, statements) {
		t.Fatalf("unexpected success: completed=%d failed=%q err=%v executed=%#v", completed, failed, err, executed)
	}
}

func TestIsEditTableApplyForFormRequiresSameTarget(t *testing.T) {
	form := &editTableFormState{connectionID: "conn-a", database: "analytics", table: "events"}
	matching := editTableApplyResult{connectionID: "conn-a", database: "analytics", table: "events"}
	if !isEditTableApplyForForm(form, matching) {
		t.Fatal("matching apply result was rejected")
	}
	cases := []editTableApplyResult{
		{connectionID: "conn-b", database: "analytics", table: "events"},
		{connectionID: "conn-a", database: "other", table: "events"},
		{connectionID: "conn-a", database: "analytics", table: "other"},
	}
	for _, result := range cases {
		if isEditTableApplyForForm(form, result) {
			t.Fatalf("stale result was accepted: %#v", result)
		}
	}
}

func TestAlterConfirmationSnapshotChangesWithTargetOrStatement(t *testing.T) {
	base := alterConfirmationSnapshot("analytics", "events", []string{"ALTER TABLE events ADD COLUMN x UInt8"})
	if base == alterConfirmationSnapshot("other", "events", []string{"ALTER TABLE events ADD COLUMN x UInt8"}) {
		t.Fatal("confirmation snapshot must include database")
	}
	if base == alterConfirmationSnapshot("analytics", "other", []string{"ALTER TABLE events ADD COLUMN x UInt8"}) {
		t.Fatal("confirmation snapshot must include table")
	}
	if base == alterConfirmationSnapshot("analytics", "events", []string{"ALTER TABLE events DROP COLUMN x"}) {
		t.Fatal("confirmation snapshot must include exact statements")
	}
}
