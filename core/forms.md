---
title: Forms & Validation
index: 3
---

LeapKit's `form` and `form/validate` packages decode HTTP forms (both `application/x-www-form-urlencoded` and `multipart/form-data`) directly into Go structs and validate submitted fields and files cleanly.

## Decoding Forms

`form.Decode(r, &dst)` parses the request form and populates a pointer to a struct. It supports struct `form:"..."` tags, nested structs, pointers, slices of structs (`Items[0].Name`), standard HTML checkboxes (`"on"`/`"off"` -> `bool`), and custom decoders.

```go
type CreateUserForm struct {
	Email    string `form:"email"`
	Age      int    `form:"age"`
	IsAdmin  bool   `form:"is_admin"` // decodes "true", "false", "1", "0", "on", "off"
}

func Create(w http.ResponseWriter, r *http.Request) {
	var data CreateUserForm
	if err := form.Decode(r, &data); err != nil {
		server.Error(w, err, http.StatusBadRequest)
		return
	}
	// ...
}
```

### Custom & Opt-In Decoders

Register a custom decoder for any type `T` with `form.RegisterCustomTypeFunc`:

```go
form.RegisterCustomTypeFunc(func(s string) (MyType, error) {
	return ParseMyType(s)
})
```

LeapKit also includes opt-in helpers for common application types so you don't have to write boilerplate decoders in every app:

```go
func init() {
	// Parse additional date layouts before falling back to Go's standard layouts
	form.RegisterDateLayouts("02/01/2006", "Jan 02, 2006")

	// Parse comma-formatted integers like "1,250,000"
	form.RegisterCommaInt()

	// Decode any UUID library type (e.g. google/uuid or gofrs/uuid)
	form.RegisterUUID(uuid.Parse)
}
```

All three opt-in decoders treat empty or whitespace-only form values as the zero value without returning an error.

## Validating Forms

Define validation rules with `validate.Fields` and `validate.Field`, then call `form.Validate(r, rules)` (which automatically parses `r.Form` if it hasn't been parsed yet):

```go
rules := validate.Fields(
	validate.Field("email",
		validate.Required("Email is required."),
		validate.EmailValid("Please enter a valid email address."),
	),
	validate.Field("role",
		validate.Required(),
		validate.OneOf("admin", "member", "guest"),
	),
	validate.Field("password",
		validate.Required("Password is required."),
		validate.MinLength(8, "Password must be at least 8 characters."),
	),
)

verrs := form.Validate(r, rules)
```

### Working with `validate.Errors`

`validate.Errors` is a `map[string][]error` with helper methods:

- `validate.NewErrors()` — creates an empty `Errors` map.
- `verrs.Add(field, err)` — appends `err` to `field` (safely ignores `nil` errors).
- `verrs.HasAny()` — returns `true` if any field has errors.
- `verrs.Has(field)` — returns `true` if `field` has at least one error.
- `verrs.ErrorStringFor(field)` — joins all error messages for `field` with `". "`.

Because `Add` ignores `nil` errors, non-form checks (such as database uniqueness or uploaded files) integrate cleanly:

```go
verrs := form.Validate(r, rules)

// File upload checks
_, fh, _ := r.FormFile("avatar")
verrs.Add("avatar", validate.FileRequired(fh))
verrs.Add("avatar", validate.FileMaxSize(fh, 5<<20, "Avatar must be 5 MB or smaller."))

// Database uniqueness check
if exists, _ := users.EmailExists(data.Email); exists {
	verrs.Add("email", errors.New("This email is already registered."))
}

if verrs.HasAny() {
	// re-render form with verrs
}
```

### Built-in Validators

```go
// Presence & options
validate.Required(message ...string) validate.ValidatorFn
validate.OneOf(allowed ...string) validate.ValidatorFn
validate.WithinOptions(options []string, message ...string) validate.ValidatorFn

// Strings & formats
validate.Matches(expected string, message ...string) validate.ValidatorFn
validate.MatchRegex(re *regexp.Regexp, message ...string) validate.ValidatorFn
validate.MinLength(min int, message ...string) validate.ValidatorFn
validate.MaxLength(max int, message ...string) validate.ValidatorFn
validate.EmailValid(message ...string) validate.ValidatorFn
validate.URLValid(message ...string) validate.ValidatorFn

// Numbers
validate.EqualTo(value float64, message ...string) validate.ValidatorFn
validate.LessThan(value float64, message ...string) validate.ValidatorFn
validate.LessThanOrEqualTo(value float64, message ...string) validate.ValidatorFn
validate.GreaterThan(value float64, message ...string) validate.ValidatorFn
validate.GreaterThanOrEqualTo(value float64, message ...string) validate.ValidatorFn

// Time
validate.TimeEqualTo(u time.Time, message ...string) validate.ValidatorFn
validate.TimeBefore(u time.Time, message ...string) validate.ValidatorFn
validate.TimeBeforeOrEqualTo(u time.Time, message ...string) validate.ValidatorFn
validate.TimeAfter(u time.Time, message ...string) validate.ValidatorFn
validate.TimeAfterOrEqualTo(u time.Time, message ...string) validate.ValidatorFn

// Multipart file helpers (return error directly for use with verrs.Add)
validate.FileRequired(fh *multipart.FileHeader, message ...string) error
validate.FileMaxSize(fh *multipart.FileHeader, maxBytes int64, message ...string) error
```

### Custom Validation Rules

Any function matching `validate.ValidatorFn` (`func([]string) error`) can be passed to `validate.Field`:

```go
func NoSpaces() validate.ValidatorFn {
	return func(values []string) error {
		for _, v := range values {
			if strings.Contains(v, " ") {
				return errors.New("must not contain spaces")
			}
		}
		return nil
	}
}
```
