package worldflags

import (
	"testing"
)

func TestGetFlags(t *testing.T) {
	for _, name := range Countries {
		_, err := GetFlag(name)
		if err != nil {
			t.Errorf("GetFlag: %v\n", err)
		}
	}
}
