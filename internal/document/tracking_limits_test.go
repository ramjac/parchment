package document

import (
	"strings"
	"testing"
	"time"
)

func TestValidateTrackingAcceptsBetweenOldAndNewLimits(t *testing.T) {
	for _, tc := range []struct {
		name    string
		size    int
		wantErr bool
	}{
		{"between old and new limits", 20 << 20, false},
		{"above new limit", 33 << 20, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Repeat("a", tc.size)
			doc := Document{Body: body, TrackedChanges: []TrackedChange{{
				ID:        "0123456789abcdef0123456789abcdef",
				Offset:    0,
				Inserted:  body,
				CreatedAt: time.Now().UTC(),
			}}}
			if err := ValidateTracking(doc); (err != nil) != tc.wantErr {
				t.Fatalf("ValidateTracking(%d bytes) error = %v, wantErr %v", tc.size, err, tc.wantErr)
			}
		})
	}
	if maxTrackedBytes != 32<<20 {
		t.Fatalf("maxTrackedBytes = %d, want %d", maxTrackedBytes, 32<<20)
	}
}
