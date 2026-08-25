package service_test

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/service"
)

func TestRuntimeCompletesOperationalRing(t *testing.T) {
	runtime, _, err := service.RecoverRuntime(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	value, err := runtime.RunDemonstration(1)
	if err != nil {
		t.Fatal(err)
	}
	if value.Phase != model.RingComplete {
		t.Fatalf("phase = %s", value.Phase)
	}
	if len(runtime.Equipment()) < 10 {
		t.Fatal("equipment chain is incomplete")
	}
}
