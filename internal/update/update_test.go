package update

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestUpdateDisabledMessage(t *testing.T) {
	got := ErrorMessage(mygo.ErrUpdatesDisabled)
	if !strings.Contains(got, "无法自我更新") {
		t.Fatalf("disabled update message: %q", got)
	}
}
