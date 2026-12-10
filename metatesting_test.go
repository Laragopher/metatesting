package metatesting_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/laragopher/metatesting"
)

// recorder is a metatesting.TB-like fake that records a fatal failure instead of stopping the test.
type recorder struct {
	testing.TB
	fatal string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(format string, args ...any) {
	r.fatal = fmt.Sprintf(format, args...)
	panic(r)
}

// run calls fn and returns what the recorder caught.
func (r *recorder) run(fn func()) {
	defer func() {
		if p := recover(); p != r {
			if p != nil {
				panic(p)
			}
		}
	}()
	fn()
}

// boom is a rule that fails with an error that is not a validation failure.
type boom struct{}

func (boom) Validate(context.Context, validation.Field) error { return errors.New("boom") }

func TestCheckReturnsNothingForAValidValue(t *testing.T) {
	t.Parallel()

	if got := metatesting.Check(t, t.Context(), rule.Max(3), "abc"); len(got) != 0 {
		t.Errorf("got %v, want no messages", got)
	}
}

func TestCheckReturnsTheFailureMessages(t *testing.T) {
	t.Parallel()

	got := metatesting.Check(t, t.Context(), rule.Required, "")
	want := []string{"The value field is required."}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCheckFailsTheTestOnARuleError(t *testing.T) {
	t.Parallel()

	rec := &recorder{TB: t}
	rec.run(func() { metatesting.Check(rec, t.Context(), boom{}, "x") })

	if rec.fatal != "metatesting: the rule returned an error: validation: value: boom" {
		t.Errorf("got %q", rec.fatal)
	}
}

// strict is a package that refuses to start when STRICT_FAIL is true.
type strict struct{}

func (strict) Register(app *laravel.Registrar) error {
	if app.Env().Bool("STRICT_FAIL", false) {
		return errors.New("strict: refused")
	}

	return fmt.Errorf("strict: env %s", app.Env().String("APP_ENV", ""))
}

func TestStartReturnsNilForAHealthyApplication(t *testing.T) {
	t.Parallel()

	if err := metatesting.Start(t, nil); err != nil {
		t.Fatal(err)
	}
}

func TestStartReturnsTheStartupErrorOfAPackage(t *testing.T) {
	t.Parallel()

	err := metatesting.Start(t, map[string]string{"STRICT_FAIL": "true"}, strict{})
	if err == nil || !strings.Contains(err.Error(), "strict: refused") {
		t.Fatalf("got %v, want the package error", err)
	}
}

func TestStartDefaultsToTheTestingEnvironment(t *testing.T) {
	t.Parallel()

	if err := metatesting.Start(t, nil, strict{}); err == nil || !strings.Contains(err.Error(), "strict: env testing") {
		t.Errorf("got %v, want the testing environment", err)
	}
}

func TestStartLetsTheEnvironmentOverrideTheDefaults(t *testing.T) {
	t.Parallel()

	err := metatesting.Start(t, map[string]string{"APP_ENV": "staging"}, strict{})
	if err == nil || !strings.Contains(err.Error(), "strict: env staging") {
		t.Errorf("got %v, want the staging environment", err)
	}
}
