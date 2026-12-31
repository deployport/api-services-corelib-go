package corelib

import (
	"encoding/json"
	"errors"

	clientruntime "go.deployport.com/specular-runtime/client"
)

// NewAccessDeniedError creates a new AccessDeniedError
func NewAccessDeniedError() *AccessDeniedError {
	s := &AccessDeniedError{}
	s.InitializeDefaults()
	return s
}

// AccessDeniedError struct
type AccessDeniedError struct {
	Message string `json:"message,omitempty" yaml:"message,omitempty"`
}

// Error implements the error interface
func (e *AccessDeniedError) Error() string {
	return e.GetMessage()
}

// Is indicates whether the given error chain contains an error of type [AccessDeniedError]
func (e *AccessDeniedError) Is(err error) bool {
	_, ok := err.(*AccessDeniedError)
	return ok
}

// IsAccessDeniedError indicates whether the given error chain contains an error of type [AccessDeniedError]
func IsAccessDeniedError(err error) bool {
	return errors.Is(err, &AccessDeniedError{})
}

// GetMessage returns the value for the field message
func (e *AccessDeniedError) GetMessage() string {
	return e.Message
}

// SetMessage sets the value for the field message
func (e *AccessDeniedError) SetMessage(message string) {
	e.Message = message
}

// StructPath returns StructPath
func (e *AccessDeniedError) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathAccessDeniedError.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *AccessDeniedError) InitializeDefaults() {
}

// accessDeniedErrorAlias is defined to help pre and post JSON marshaling without recursive loops
type accessDeniedErrorAlias AccessDeniedError

// UnmarshalJSON implements json.Unmarshaler
func (e *AccessDeniedError) UnmarshalJSON(data []byte) error {
	var alias accessDeniedErrorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*AccessDeniedError)(&alias)).InitializeDefaults()
	*e = AccessDeniedError(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e AccessDeniedError) MarshalJSON() ([]byte, error) {
	alias := accessDeniedErrorAlias(e)
	return json.Marshal(alias)
}

// NewForbiddenError creates a new ForbiddenError
func NewForbiddenError() *ForbiddenError {
	s := &ForbiddenError{}
	s.InitializeDefaults()
	return s
}

// ForbiddenError struct
type ForbiddenError struct {
	Message string `json:"message,omitempty" yaml:"message,omitempty"`
}

// Error implements the error interface
func (e *ForbiddenError) Error() string {
	return e.GetMessage()
}

// Is indicates whether the given error chain contains an error of type [ForbiddenError]
func (e *ForbiddenError) Is(err error) bool {
	_, ok := err.(*ForbiddenError)
	return ok
}

// IsForbiddenError indicates whether the given error chain contains an error of type [ForbiddenError]
func IsForbiddenError(err error) bool {
	return errors.Is(err, &ForbiddenError{})
}

// GetMessage returns the value for the field message
func (e *ForbiddenError) GetMessage() string {
	return e.Message
}

// SetMessage sets the value for the field message
func (e *ForbiddenError) SetMessage(message string) {
	e.Message = message
}

// StructPath returns StructPath
func (e *ForbiddenError) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathForbiddenError.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *ForbiddenError) InitializeDefaults() {
}

// forbiddenErrorAlias is defined to help pre and post JSON marshaling without recursive loops
type forbiddenErrorAlias ForbiddenError

// UnmarshalJSON implements json.Unmarshaler
func (e *ForbiddenError) UnmarshalJSON(data []byte) error {
	var alias forbiddenErrorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*ForbiddenError)(&alias)).InitializeDefaults()
	*e = ForbiddenError(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e ForbiddenError) MarshalJSON() ([]byte, error) {
	alias := forbiddenErrorAlias(e)
	return json.Marshal(alias)
}

// NewErrorAction creates a new ErrorAction
func NewErrorAction() *ErrorAction {
	s := &ErrorAction{}
	s.InitializeDefaults()
	return s
}

// ErrorAction - A localized call-to-action surfaced alongside a problem. Title and URL
// are already resolved to a specific locale; clients render them as-is.
type ErrorAction struct {
	// Optional stable identifier. Clients can key on it to apply custom
	// presentation (icon, ordering) per well-known action.
	Id string `json:"id,omitempty" yaml:"id,omitempty"`
	// BCP 47 tag of the locale the title and url were resolved to. May
	// differ from the caller's requested locale when a fallback was used.
	Locale *string `json:"locale,omitempty" yaml:"locale,omitempty"`
	Title  string  `json:"title,omitempty" yaml:"title,omitempty"`
	Url    *string `json:"url,omitempty" yaml:"url,omitempty"`
}

// GetId returns the value for the field id
func (e *ErrorAction) GetId() string {
	return e.Id
}

// SetId sets the value for the field id
func (e *ErrorAction) SetId(id string) {
	e.Id = id
}

// GetLocale returns the value for the field locale
func (e *ErrorAction) GetLocale() *string {
	return e.Locale
}

// SetLocale sets the value for the field locale
func (e *ErrorAction) SetLocale(locale *string) {
	e.Locale = locale
}

// GetTitle returns the value for the field title
func (e *ErrorAction) GetTitle() string {
	return e.Title
}

// SetTitle sets the value for the field title
func (e *ErrorAction) SetTitle(title string) {
	e.Title = title
}

// GetUrl returns the value for the field url
func (e *ErrorAction) GetUrl() *string {
	return e.Url
}

// SetUrl sets the value for the field url
func (e *ErrorAction) SetUrl(url *string) {
	e.Url = url
}

// StructPath returns StructPath
func (e *ErrorAction) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathErrorAction.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *ErrorAction) InitializeDefaults() {
}

// errorActionAlias is defined to help pre and post JSON marshaling without recursive loops
type errorActionAlias ErrorAction

// UnmarshalJSON implements json.Unmarshaler
func (e *ErrorAction) UnmarshalJSON(data []byte) error {
	var alias errorActionAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*ErrorAction)(&alias)).InitializeDefaults()
	*e = ErrorAction(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e ErrorAction) MarshalJSON() ([]byte, error) {
	alias := errorActionAlias(e)
	return json.Marshal(alias)
}

// NewThrottledError creates a new ThrottledError
func NewThrottledError() *ThrottledError {
	s := &ThrottledError{}
	s.InitializeDefaults()
	return s
}

// ThrottledError - Raised when the caller is being throttled and should retry later.
type ThrottledError struct {
	// Optional calls-to-action to help the caller (e.g. support, upgrade,
	// docs links), ordered most-specific first. Empty when none apply.
	Actions []*ErrorAction `json:"actions,omitempty" yaml:"actions,omitempty"`
	Message string         `json:"message,omitempty" yaml:"message,omitempty"`
	// Milliseconds the caller should wait before retrying.
	RetryAfterMs *int64 `json:"retryAfterMs,omitempty" yaml:"retryAfterMs,omitempty"`
}

// Error implements the error interface
func (e *ThrottledError) Error() string {
	return e.GetMessage()
}

// Is indicates whether the given error chain contains an error of type [ThrottledError]
func (e *ThrottledError) Is(err error) bool {
	_, ok := err.(*ThrottledError)
	return ok
}

// IsThrottledError indicates whether the given error chain contains an error of type [ThrottledError]
func IsThrottledError(err error) bool {
	return errors.Is(err, &ThrottledError{})
}

// HTTPStatus returns the advisory HTTP status this error is served with, as
// declared by @specular:Status(429). It satisfies
// [clientruntime.HTTPStatusCarrier]. The envelope stays authoritative.
func (e *ThrottledError) HTTPStatus() int {
	return 429
}

// GetActions returns the value for the field actions
func (e *ThrottledError) GetActions() []*ErrorAction {
	return e.Actions
}

// SetActions sets the value for the field actions
func (e *ThrottledError) SetActions(actions []*ErrorAction) {
	e.Actions = actions
}

// GetMessage returns the value for the field message
func (e *ThrottledError) GetMessage() string {
	return e.Message
}

// SetMessage sets the value for the field message
func (e *ThrottledError) SetMessage(message string) {
	e.Message = message
}

// GetRetryAfterMs returns the value for the field retryAfterMs
func (e *ThrottledError) GetRetryAfterMs() *int64 {
	return e.RetryAfterMs
}

// SetRetryAfterMs sets the value for the field retryAfterMs
func (e *ThrottledError) SetRetryAfterMs(retryAfterMs *int64) {
	e.RetryAfterMs = retryAfterMs
}

// StructPath returns StructPath
func (e *ThrottledError) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathThrottledError.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *ThrottledError) InitializeDefaults() {
}

// throttledErrorAlias is defined to help pre and post JSON marshaling without recursive loops
type throttledErrorAlias ThrottledError

// UnmarshalJSON implements json.Unmarshaler
func (e *ThrottledError) UnmarshalJSON(data []byte) error {
	var alias throttledErrorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*ThrottledError)(&alias)).InitializeDefaults()
	*e = ThrottledError(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e ThrottledError) MarshalJSON() ([]byte, error) {
	alias := throttledErrorAlias(e)
	return json.Marshal(alias)
}

// NewQuotaExceededError creates a new QuotaExceededError
func NewQuotaExceededError() *QuotaExceededError {
	s := &QuotaExceededError{}
	s.InitializeDefaults()
	return s
}

// QuotaExceededError - Raised when a resource quota has been exceeded.
type QuotaExceededError struct {
	// Optional calls-to-action to help the caller (e.g. request an increase,
	// upgrade, docs links), ordered most-specific first. Empty when none apply.
	Actions []*ErrorAction `json:"actions,omitempty" yaml:"actions,omitempty"`
	Message string         `json:"message,omitempty" yaml:"message,omitempty"`
}

// Error implements the error interface
func (e *QuotaExceededError) Error() string {
	return e.GetMessage()
}

// Is indicates whether the given error chain contains an error of type [QuotaExceededError]
func (e *QuotaExceededError) Is(err error) bool {
	_, ok := err.(*QuotaExceededError)
	return ok
}

// IsQuotaExceededError indicates whether the given error chain contains an error of type [QuotaExceededError]
func IsQuotaExceededError(err error) bool {
	return errors.Is(err, &QuotaExceededError{})
}

// GetActions returns the value for the field actions
func (e *QuotaExceededError) GetActions() []*ErrorAction {
	return e.Actions
}

// SetActions sets the value for the field actions
func (e *QuotaExceededError) SetActions(actions []*ErrorAction) {
	e.Actions = actions
}

// GetMessage returns the value for the field message
func (e *QuotaExceededError) GetMessage() string {
	return e.Message
}

// SetMessage sets the value for the field message
func (e *QuotaExceededError) SetMessage(message string) {
	e.Message = message
}

// StructPath returns StructPath
func (e *QuotaExceededError) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathQuotaExceededError.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *QuotaExceededError) InitializeDefaults() {
}

// quotaExceededErrorAlias is defined to help pre and post JSON marshaling without recursive loops
type quotaExceededErrorAlias QuotaExceededError

// UnmarshalJSON implements json.Unmarshaler
func (e *QuotaExceededError) UnmarshalJSON(data []byte) error {
	var alias quotaExceededErrorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*QuotaExceededError)(&alias)).InitializeDefaults()
	*e = QuotaExceededError(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e QuotaExceededError) MarshalJSON() ([]byte, error) {
	alias := quotaExceededErrorAlias(e)
	return json.Marshal(alias)
}

// NewPlanUpgradeRequiredError creates a new PlanUpgradeRequiredError
func NewPlanUpgradeRequiredError() *PlanUpgradeRequiredError {
	s := &PlanUpgradeRequiredError{}
	s.InitializeDefaults()
	return s
}

// PlanUpgradeRequiredError - Raised when the account's plan for a service does not include what was asked.
type PlanUpgradeRequiredError struct {
	// Optional calls-to-action to help the caller (e.g. get the plan),
	// ordered most-specific first. Empty when none apply.
	Actions []*ErrorAction `json:"actions,omitempty" yaml:"actions,omitempty"`
	Message string         `json:"message,omitempty" yaml:"message,omitempty"`
	// The service whose plan does not include it, by its namespace.
	Namespace string `json:"namespace,omitempty" yaml:"namespace,omitempty"`
}

// Error implements the error interface
func (e *PlanUpgradeRequiredError) Error() string {
	return e.GetMessage()
}

// Is indicates whether the given error chain contains an error of type [PlanUpgradeRequiredError]
func (e *PlanUpgradeRequiredError) Is(err error) bool {
	_, ok := err.(*PlanUpgradeRequiredError)
	return ok
}

// IsPlanUpgradeRequiredError indicates whether the given error chain contains an error of type [PlanUpgradeRequiredError]
func IsPlanUpgradeRequiredError(err error) bool {
	return errors.Is(err, &PlanUpgradeRequiredError{})
}

// GetActions returns the value for the field actions
func (e *PlanUpgradeRequiredError) GetActions() []*ErrorAction {
	return e.Actions
}

// SetActions sets the value for the field actions
func (e *PlanUpgradeRequiredError) SetActions(actions []*ErrorAction) {
	e.Actions = actions
}

// GetMessage returns the value for the field message
func (e *PlanUpgradeRequiredError) GetMessage() string {
	return e.Message
}

// SetMessage sets the value for the field message
func (e *PlanUpgradeRequiredError) SetMessage(message string) {
	e.Message = message
}

// GetNamespace returns the value for the field namespace
func (e *PlanUpgradeRequiredError) GetNamespace() string {
	return e.Namespace
}

// SetNamespace sets the value for the field namespace
func (e *PlanUpgradeRequiredError) SetNamespace(namespace string) {
	e.Namespace = namespace
}

// StructPath returns StructPath
func (e *PlanUpgradeRequiredError) StructPath() clientruntime.StructPath {
	return *localSpecularMeta.structPathPlanUpgradeRequiredError.Path()
}

// InitializeDefaults initializes the default values in the struct
func (e *PlanUpgradeRequiredError) InitializeDefaults() {
}

// planUpgradeRequiredErrorAlias is defined to help pre and post JSON marshaling without recursive loops
type planUpgradeRequiredErrorAlias PlanUpgradeRequiredError

// UnmarshalJSON implements json.Unmarshaler
func (e *PlanUpgradeRequiredError) UnmarshalJSON(data []byte) error {
	var alias planUpgradeRequiredErrorAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	((*PlanUpgradeRequiredError)(&alias)).InitializeDefaults()
	*e = PlanUpgradeRequiredError(alias)
	return nil
}

// MarshalJSON implements json.Marshaler
func (e PlanUpgradeRequiredError) MarshalJSON() ([]byte, error) {
	alias := planUpgradeRequiredErrorAlias(e)
	return json.Marshal(alias)
}

// SignedOperationV1 entity
// Marks an operation with digital signature authentication for id4ntity verification
type SignedOperationV1 struct {
}

// RequiresPermission entity
// Action and resource asserted against current identity permissions, can be used multiple times.
type RequiresPermission struct {
	// The action, with its service
	Action string
	// When the check runs. Absent means always
	Condition *string
	// The resource, with its service. Values in angle brackets are filled in on each call
	Resource string
}

// ServiceSignatureV1 entity
type ServiceSignatureV1 struct {
	ServiceName string
}

var packagePath = clientruntime.ModulePathFromTrustedValues(
	"deployport",
	"corelib",
)

func newSpecularPackage() (pk *clientruntime.Package, err error) {
	pk = clientruntime.NewPackage(packagePath)
	localSpecularMeta.structPathAccessDeniedError, err = pk.NewType(
		"AccessDeniedError",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewAccessDeniedError()
		}),
	)
	if err != nil {
		return nil, err
	}
	localSpecularMeta.structPathForbiddenError, err = pk.NewType(
		"ForbiddenError",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewForbiddenError()
		}),
	)
	if err != nil {
		return nil, err
	}
	localSpecularMeta.structPathErrorAction, err = pk.NewType(
		"ErrorAction",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewErrorAction()
		}),
	)
	if err != nil {
		return nil, err
	}
	localSpecularMeta.structPathThrottledError, err = pk.NewType(
		"ThrottledError",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewThrottledError()
		}),
	)
	if err != nil {
		return nil, err
	}
	localSpecularMeta.structPathQuotaExceededError, err = pk.NewType(
		"QuotaExceededError",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewQuotaExceededError()
		}),
	)
	if err != nil {
		return nil, err
	}
	localSpecularMeta.structPathPlanUpgradeRequiredError, err = pk.NewType(
		"PlanUpgradeRequiredError",
		clientruntime.TypeBuilder(func() clientruntime.Struct {
			return NewPlanUpgradeRequiredError()
		}),
	)
	if err != nil {
		return nil, err
	}

	return pk, nil
}

func init() {
	initSpecularMeta()
}

func initSpecularMeta() {
	pk, err := newSpecularPackage()
	if err != nil {
		panic(errors.New("failed to initialize shared allow package deployport/corelib"))
	}
	localSpecularMeta.mod = pk
}

// SpecularMetaInfo defines metadata of the specular module
type SpecularMetaInfo struct {
	mod                                *clientruntime.Package
	structPathAccessDeniedError        *clientruntime.StructDefinition
	structPathForbiddenError           *clientruntime.StructDefinition
	structPathErrorAction              *clientruntime.StructDefinition
	structPathThrottledError           *clientruntime.StructDefinition
	structPathQuotaExceededError       *clientruntime.StructDefinition
	structPathPlanUpgradeRequiredError *clientruntime.StructDefinition
}

// Module returns the module definition
func (m *SpecularMetaInfo) Module() *clientruntime.Package {
	return m.mod
}

// AccessDeniedErrorStruct allows easy access to structure
func (m *SpecularMetaInfo) AccessDeniedErrorStruct() *clientruntime.StructDefinition {
	return m.structPathAccessDeniedError
}

// ForbiddenErrorStruct allows easy access to structure
func (m *SpecularMetaInfo) ForbiddenErrorStruct() *clientruntime.StructDefinition {
	return m.structPathForbiddenError
}

// ErrorActionStruct allows easy access to structure
func (m *SpecularMetaInfo) ErrorActionStruct() *clientruntime.StructDefinition {
	return m.structPathErrorAction
}

// ThrottledErrorStruct allows easy access to structure
func (m *SpecularMetaInfo) ThrottledErrorStruct() *clientruntime.StructDefinition {
	return m.structPathThrottledError
}

// QuotaExceededErrorStruct allows easy access to structure
func (m *SpecularMetaInfo) QuotaExceededErrorStruct() *clientruntime.StructDefinition {
	return m.structPathQuotaExceededError
}

// PlanUpgradeRequiredErrorStruct allows easy access to structure
func (m *SpecularMetaInfo) PlanUpgradeRequiredErrorStruct() *clientruntime.StructDefinition {
	return m.structPathPlanUpgradeRequiredError
}

var localSpecularMeta *SpecularMetaInfo = &SpecularMetaInfo{}

// SpecularMeta returns metadata of the specular module
func SpecularMeta() *SpecularMetaInfo {
	return localSpecularMeta
}
