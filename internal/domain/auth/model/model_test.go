package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuthMethodJWTNormalize(t *testing.T) {
	t.Run("provider or kid is required", func(t *testing.T) {
		item := AuthMethodJWT{}
		err := item.Normalize()
		require.Error(t, err)
		require.Contains(t, err.Error(), "provider: empty")

		item = AuthMethodJWT{Provider: " corp "}
		require.NoError(t, item.Normalize())
		require.Equal(t, "corp", item.Provider)
		require.Equal(t, "", item.Kid)

		item = AuthMethodJWT{Kid: "kid-1"}
		require.NoError(t, item.Normalize())
	})

	t.Run("trims and deduplicates roles", func(t *testing.T) {
		item := AuthMethodJWT{
			Kid: " kid-1 ",
			Roles: []string{
				" admin ",
				"admin",
				" ",
				"moderator",
			},
		}

		err := item.Normalize()
		require.NoError(t, err)
		require.Equal(t, "kid-1", item.Kid)
		require.Equal(t, []string{"admin", "moderator"}, item.Roles)
	})
}

func TestAuthMethodIPValidationNormalize(t *testing.T) {
	for _, ip := range []string{"1.1.1.1", " 195.162.14.0/23 ", "195.162.14.5/23", "2001:db8::1", "2001:db8::/64", "{{OFFICE_IP}}"} {
		t.Run("valid "+ip, func(t *testing.T) {
			item := AuthMethodIPValidation{AllowedIps: []AuthMethodIPValidationItem{{Ip: ip}}}
			require.NoError(t, item.Normalize())
		})
	}

	for _, ip := range []string{"1.1.1", "195.162.14.0/33", "office", "1.1.1.1-1.1.1.9"} {
		t.Run("invalid "+ip, func(t *testing.T) {
			item := AuthMethodIPValidation{AllowedIps: []AuthMethodIPValidationItem{{Ip: "1.1.1.1"}, {Ip: ip}}}
			err := item.Normalize()
			require.Error(t, err)
			require.Contains(t, err.Error(), "allowed_ips[1]")
		})
	}
}
