package config

import "testing"

func TestTailcatOnlyIncludingLegacyDirectUpgrade(t *testing.T) {
	for _, value := range []string{"", "tailcat", "direct"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("VPN20_TRANSPORT", value)
			cfg, err := FromEnv()
			if err != nil {
				t.Fatal(err)
			}
			if !cfg.Tailcat {
				t.Fatal("legacy configuration enabled direct transport")
			}
		})
	}
}
