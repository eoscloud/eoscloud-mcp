package client

import (
	"context"
	"log"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/viper"
)

const FlagLoadBalancers = "load-balancers"

const FlagNetworkPeerings = "network-peerings"

// flagViperKeys maps each flag key to the Viper key backing it.
var flagViperKeys = map[string]string{
	FlagLoadBalancers:   ViperKeyFeatureLoadBalancers,
	FlagNetworkPeerings: ViperKeyFeatureNetworkPeerings,
}

// viperProvider is a minimal OpenFeature provider resolving boolean flags
// from Viper. Only BooleanEvaluation does real work; this server has no
// non-boolean flags.
type viperProvider struct{}

var _ openfeature.FeatureProvider = viperProvider{}

func (viperProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "eoscloud-mcp-viper-provider"}
}

func (viperProvider) BooleanEvaluation(_ context.Context, flag string, defaultValue bool, _ openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	key, ok := flagViperKeys[flag]
	if !ok {
		return openfeature.BoolResolutionDetail{
			Value: defaultValue,
			ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
				Reason:          openfeature.ErrorReason,
				ResolutionError: openfeature.NewFlagNotFoundResolutionError("unknown flag " + flag),
			},
		}
	}
	if !viper.IsSet(key) {
		return openfeature.BoolResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.DefaultReason},
		}
	}
	return openfeature.BoolResolutionDetail{
		Value:                    viper.GetBool(key),
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (viperProvider) StringEvaluation(_ context.Context, _ string, defaultValue string, _ openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	return openfeature.StringResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.DefaultReason}}
}

func (viperProvider) FloatEvaluation(_ context.Context, _ string, defaultValue float64, _ openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	return openfeature.FloatResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.DefaultReason}}
}

func (viperProvider) IntEvaluation(_ context.Context, _ string, defaultValue int64, _ openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	return openfeature.IntResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.DefaultReason}}
}

func (viperProvider) ObjectEvaluation(_ context.Context, _ string, defaultValue any, _ openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	return openfeature.InterfaceResolutionDetail{Value: defaultValue, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.DefaultReason}}
}

func (viperProvider) Hooks() []openfeature.Hook { return nil }

// SetupFeatureFlags installs the Viper-backed provider used by FeatureEnabled.
func SetupFeatureFlags() {
	if err := openfeature.SetProviderAndWait(viperProvider{}); err != nil {
		log.Fatal(err)
	}
}

// FeatureEnabled reports whether the named flag  is enabled.
func FeatureEnabled(flag string) bool {
	client := openfeature.NewClient("eoscloud-mcp")
	return client.Boolean(context.Background(), flag, false, openfeature.EvaluationContext{})
}
