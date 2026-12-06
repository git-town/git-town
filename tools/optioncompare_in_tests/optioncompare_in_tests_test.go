package main

import "testing"

func TestShouldSkipPath(t *testing.T) {
	t.Parallel()
	tests := map[string]bool{
		".":                             false,
		".rumdl_cache":                  true,
		".rumdl_cache/0.1/file_test.go": true,
		"./.rumdl_cache/file_test.go":   true,
		".rumdl_cache_other/a_test.go":  false,
		"internal/config/a_test.go":     false,
		"internal/vendor/a_test.go":     false,
		"vendor":                        true,
		"vendor/github.com/a_test.go":   true,
		"vendor_test.go":                false,
	}
	for give, want := range tests {
		t.Run(give, func(t *testing.T) {
			t.Parallel()
			have := shouldSkipPath(give)
			if have != want {
				t.Errorf("shouldSkipPath(%q): want %t, have %t", give, want, have)
			}
		})
	}
}
