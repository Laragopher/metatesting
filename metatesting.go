// Package metatesting holds two helpers shared by the tests of Laravel Go packages: Check runs one validation
// rule against one value, and Start boots an application to read its startup error.
package metatesting

import (
	"context"
	"maps"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Check validates value as a field named "value" with the given rule and returns the failure messages, which
// are empty when the value is valid. It fails the test when the rule returns an error that is not a validation
// failure.
func Check(t testing.TB, ctx context.Context, r validation.Rule, value any) []string {
	t.Helper()

	var form struct {
		Value any `json:"value"`
	}
	form.Value = value

	errs, err := validation.Validate(ctx, &form, rule.Field(&form.Value, r))
	if err != nil {
		t.Fatalf("metatesting: the rule returned an error: %v", err)
	}

	return errs.Messages("value")
}

// Start boots an application with env and packages without the test client, and returns the startup error,
// if any. The application is closed when the test ends. The environment is "testing" with a fresh APP_KEY; env
// overrides both, and an empty value clears a variable.
func Start(t testing.TB, env map[string]string, packages ...laravel.Package) error {
	t.Helper()

	vars := map[string]string{
		"APP_ENV": string(config.Testing),
		"APP_KEY": crypt.GenerateKey(crypt.AES256CBC),
	}
	maps.Copy(vars, env)

	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(vars),
		Packages: packages,
	})
	if err == nil {
		t.Cleanup(func() { _ = app.Close() })
	}

	return err
}
