package client

import (
	"testing"

	"github.com/spf13/viper"
)

func TestFeatureEnabled(t *testing.T) {
	t.Run("unknown flag resolves to false", func(t *testing.T) {
		resetViper(t)
		SetupFeatureFlags()

		if FeatureEnabled("does-not-exist") {
			t.Error("expected an unknown flag to resolve to false")
		}
	})
}

func TestLoadBalancersFeatureFlag(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		resetViper(t)
		SetupFeatureFlags()

		if FeatureEnabled(FlagLoadBalancers) {
			t.Error("expected load-balancers flag to be disabled with no viper value set")
		}
	})

	t.Run("enabled via viper", func(t *testing.T) {
		resetViper(t)
		SetupFeatureFlags()
		viper.Set(ViperKeyFeatureLoadBalancers, true)

		if !FeatureEnabled(FlagLoadBalancers) {
			t.Error("expected load-balancers flag to be enabled once its viper key is set")
		}
	})

	t.Run("enabled via bound env var", func(t *testing.T) {
		resetViper(t)
		MustBindEnv(ViperKeyFeatureLoadBalancers, EnvNameFeatureLoadBalancers)
		t.Setenv(EnvNameFeatureLoadBalancers, "1")
		SetupFeatureFlags()

		if !FeatureEnabled(FlagLoadBalancers) {
			t.Error("expected load-balancers flag to be enabled when its env var is truthy")
		}
	})
}

func TestNetworkPeeringsFeatureFlag(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		resetViper(t)
		SetupFeatureFlags()

		if FeatureEnabled(FlagNetworkPeerings) {
			t.Error("expected network-peerings flag to be disabled with no viper value set")
		}
	})

	t.Run("enabled via viper", func(t *testing.T) {
		resetViper(t)
		SetupFeatureFlags()
		viper.Set(ViperKeyFeatureNetworkPeerings, true)

		if !FeatureEnabled(FlagNetworkPeerings) {
			t.Error("expected network-peerings flag to be enabled once its viper key is set")
		}
	})

	t.Run("enabled via bound env var", func(t *testing.T) {
		resetViper(t)
		MustBindEnv(ViperKeyFeatureNetworkPeerings, EnvNameFeatureNetworkPeerings)
		t.Setenv(EnvNameFeatureNetworkPeerings, "1")
		SetupFeatureFlags()

		if !FeatureEnabled(FlagNetworkPeerings) {
			t.Error("expected network-peerings flag to be enabled when its env var is truthy")
		}
	})
}
