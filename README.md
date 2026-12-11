# MetaTesting

[![Tests](https://github.com/Laragopher/metatesting/actions/workflows/tests.yml/badge.svg?branch=0.x)](https://github.com/Laragopher/metatesting/actions/workflows/tests.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/laragopher/metatesting.svg)](https://pkg.go.dev/github.com/laragopher/metatesting)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Laragopher/metatesting)](go.mod)
[![License](https://img.shields.io/github/license/Laragopher/metatesting)](LICENSE.md)

Testing helpers for Laravel Go packages: check a rule, boot an app for startup errors.

```go
import "github.com/laragopher/metatesting"

messages := metatesting.Check(t, ctx, rut.Valid(), "14328145-K")
err := metatesting.Start(t, map[string]string{"RUT_BLACKLIST_DUMMIES": "maybe"}, rut.New())
```

## Requirements

* Go 1.27 or later
* Laravel Go (`go.laravel.com`) v0.3.0

## Installation

Require it as a test dependency of your package:

```shell
go get github.com/laragopher/metatesting
```

Import it only from `_test.go` files, so it never reaches the users of your package.

## Checking a rule

`Check()` validates one value with one rule, as a field named `value`, and returns the failure messages. The slice is empty when the value is valid. A rule that returns an error that is not a validation failure fails the test.

```go
got := metatesting.Check(t, ctx, rule.Required, "")
// []string{"The value field is required."}
```

## Starting an application

`Start()` boots an application with the packages you pass, without the test client, and returns the startup error. Use it to test a package that refuses to start with a bad setting. The application is closed when the test ends.

```go
err := metatesting.Start(t, map[string]string{"TURNSTILE_SECRET": ""}, turnstile.New())
if err == nil {
	t.Fatal("expected a startup error")
}
```

It sets `APP_ENV` to `testing` and `APP_KEY` to a fresh key. Values in `env` override both, and an empty value clears a variable.

Both helpers take a `testing.TB`, so you can pass a test or a benchmark.

## Differences from the PHP package

The PHP package gives assertions for service providers and for isolating middleware, form requests, rules, casts, builders and pipelines. Laravel Go has no container, provider boot, config merge, validator registry, gate registry or pipeline to assert on, and `laraveltest` and `webtest` already test the behavior through requests. Only two helpers saved code that every port wrote by hand, so only those two are ported.

### PHP assertion -> Go test

| PHP assertion | Go test |
|---|---|
| `validation($data, $rule)->assertPasses()` / `assertFails($message)` | `metatesting.Check(t, ctx, rule, value)` (ported) |
| Boot the app and expect an exception | `metatesting.Start(t, env, packages...)` (ported) |
| `assertHasServices`, `assertHasSingletons`, `assertHasShared`, `assertHasAlias` | `laravel.ServicesOf[T](client.Context())`; there is no container |
| `assertRouteByName` | `client.Route(name, params...)` fails the test when the route is missing |
| `assertRouteByUri` | `client.Get(uri)` then `AssertStatus` or `AssertNotFound` |
| `assertHasViews` | `res.AssertRenders(name, data)`, `AssertViewIs`, `AssertViewHas`, `AssertSee` |
| `assertHasCommand`, `assertHasCommandParameters` | `client.Command("name --flag")` then `AssertSuccessful`, `AssertFailed`, `AssertOutputContains` |
| `assertHasScheduledTask` | Call the task function; `client.Tick(name)` runs a tick |
| `assertHasListeners` | `eventtest.New(client)` then `AssertDispatched[E]`, or assert the listener's side effect |
| `assertHasMiddlewareAlias`, `assertHasGlobalMiddleware`, `assertHasMiddlewareInGroup`, `middleware()->post()` | Host route with `route.Get(path, handler).Middleware(m)` in the test app, then send the request |
| `assertCan`, `assertCannot`, `assertUserCan` | `auth.Allows(ctx, &user, ability)`, or `client.ActingAs(&u)` and a request |
| `formRequest()->assertAllowed/assertDenied/assertValidationPasses/Fails` | Request to a route using `r.Validate[T]()`: `AssertForbidden`, `AssertInvalid`, `AssertInvalidMessage`, `AssertValid` |
| `cast()->assertCastTo/assertCastToRaw` | `model.Create` then `client.AssertDatabaseHas(table, db.Values)` and read the row back |
| `mockQueryFor()` | In-memory sqlite with `laraveltest.RefreshDatabase` |
| `service()`, `serviceOnce()`, `unmock()` | Replace the typed service per test app: `services.From(client.Context()).X = fake` |

### Dropped features

These have no Laravel Go counterpart, so there is nothing to port:

* `assertHasDriver`: there are no manager objects. Set the env that selects the store or transport and exercise the feature.
* `assertConfigMerged`: config is defaults, env and `configure` functions. Test it with `laraveltest.Env` and the `configure` argument.
* `assertPublishes`, `assertPublishesMigrations`: only views are publishable (`vendor:publish`), and migrations are registered, not published.
* `assertHasTranslations`: there are no translations.
* `assertHasBladeComponent`, `assertHasBladeDirectives`: views use `html/template`; there is no Blade.
* `assertHasValidationRules`: rules are values, there is no rule registry.
* `assertRouteByAction`: handlers are functions, not action strings.
* `assertGateHasAbility`, `assertGateHasPolicy`: abilities are plain functions, there is no gate registry.
* `assertHasMacro`: there is no `Macroable`.
* `pipeline()->assertPipes/assertVia/isolatePipe`: Laravel Go v0.3.0 has no pipeline; the middleware chain is a `web.Stack`.

### Fixed bugs

The PHP package had bugs in the pipeline helper, the form request helper, the authorization and scheduler helpers, and some failure messages. They sit in features that are not ported, so there is nothing to fix in Go. Upstream fixes (Laragear/MetaTesting, 4.x):

- [#17](https://github.com/Laragear/MetaTesting/pull/17) pipes with arguments.
- [#18](https://github.com/Laragear/MetaTesting/pull/18) form request `assertAllowed`/`assertDenied`.
- [#19](https://github.com/Laragear/MetaTesting/pull/19) array abilities in authorization messages.
- [#20](https://github.com/Laragear/MetaTesting/pull/20) scheduler assertions.
- [#21](https://github.com/Laragear/MetaTesting/pull/21) failure message wording.
- [#22](https://github.com/Laragear/MetaTesting/pull/22) unregistered command in `assertHasCommandParameters`.
- [#23](https://github.com/Laragear/MetaTesting/pull/23) stale builder mock.
- [#24](https://github.com/Laragear/MetaTesting/pull/24) README fixes.

## License

This package is licensed under the [MIT License](LICENSE.md).
