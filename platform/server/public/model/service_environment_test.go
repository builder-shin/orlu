package model_test

import (
	"os"
	"testing"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/stretchr/testify/require"
)

// TestGetServiceEnvironment verifies the semantics of the ORLU_SERVICEENVIRONMENT environment
// variable when explicitly configured as well as when left undefined or empty.
//
// To guard against accidental use of production keys (especially telemetry), all development and
// testing defaults to the test service environment, making it impossible to test the production
// semantics at the unit test level. Validating the default, enterprise service environment is left
// to smoketests before releasing.
func TestGetServiceEnvironment(t *testing.T) {
	t.Run("no env defaults to dev (without production tag)", func(t *testing.T) {
		require.Equal(t, model.ServiceEnvironmentDev, model.GetServiceEnvironment())
	})
	t.Run("empty string defaults to dev (without production tag)", func(t *testing.T) {
		os.Setenv("ORLU_SERVICEENVIRONMENT", "")
		defer os.Unsetenv("ORLU_SERVICEENVIRONMENT")
		require.Equal(t, model.ServiceEnvironmentDev, model.GetServiceEnvironment())
	})
	t.Run("production", func(t *testing.T) {
		os.Setenv("ORLU_SERVICEENVIRONMENT", "production")
		defer os.Unsetenv("ORLU_SERVICEENVIRONMENT")
		require.Equal(t, model.ServiceEnvironmentProduction, model.GetServiceEnvironment())
	})
	t.Run("test", func(t *testing.T) {
		os.Setenv("ORLU_SERVICEENVIRONMENT", "test")
		defer os.Unsetenv("ORLU_SERVICEENVIRONMENT")
		require.Equal(t, model.ServiceEnvironmentTest, model.GetServiceEnvironment())
	})
	t.Run("dev", func(t *testing.T) {
		os.Setenv("ORLU_SERVICEENVIRONMENT", "dev")
		defer os.Unsetenv("ORLU_SERVICEENVIRONMENT")
		require.Equal(t, model.ServiceEnvironmentDev, model.GetServiceEnvironment())
	})
	t.Run("whitespace and case insensitive", func(t *testing.T) {
		os.Setenv("ORLU_SERVICEENVIRONMENT", "   Test  ")
		defer os.Unsetenv("ORLU_SERVICEENVIRONMENT")
		require.Equal(t, model.ServiceEnvironmentTest, model.GetServiceEnvironment())
	})
}
