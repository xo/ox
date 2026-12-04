package ox

import (
	"cmp"
	"context"
	"encoding"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Value is the value interface.
type Value interface {
	Type() Type
	Val() any
	SetSet(bool)
	WasSet() bool
	Set(string) error
	Get() (string, error)
	String() string
}

// anyVal wraps a value.
type anyVal[T any] struct {
	typ   Type
	valid func(any) error
	set   bool
	v     T
}

// NewVal returns a [Value] func storing the value as type T.
func NewVal[T any](opts ...Option) func() (Value, error) {
	return func() (Value, error) {
		val := &anyVal[T]{
			typ: typeType[T](),
		}
		if err := Apply(val, opts...); err != nil {
			return nil, err
		}
		return val, nil
	}
}

func (val *anyVal[T]) Type() Type {
	return val.typ
}

func (val *anyVal[T]) Val() any {
	return val.v
}

func (val *anyVal[T]) SetType(typ Type) {
	val.typ = typ
}

func (val *anyVal[T]) SetSet(set bool) {
	val.set = set
}

func (val *anyVal[T]) WasSet() bool {
	return val.set
}

func (val *anyVal[T]) SetValid(valid func(any) error) {
	val.valid = valid
}

func (val *anyVal[T]) Set(s string) error {
	var value any = s
	switch val.typ {
	case Base64T:
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidValue, err)
		}
		value = b
	case HexT:
		b, err := hex.DecodeString(s)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidValue, err)
		}
		value = b
	case ByteT:
		s, err := asByte(s)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidValue, err)
		}
		value = s
	case RuneT:
		s, err := asRune(s)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidValue, err)
		}
		value = s
	case CountT:
		inc(&val.v, 1)
		return nil
	}
	// convert
	z, err := as[T](value, layout(val.v))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}
	// validate
	v, ok := z.(T)
	switch {
	case !ok:
		return fmt.Errorf("%w: %T->%T", ErrInvalidConversion, value, val.v)
	case val.valid != nil:
		if err := val.valid(v); err != nil {
			return err
		}
	}
	val.v = v
	return nil
}

func (val *anyVal[T]) Get() (string, error) {
	if invalid(val.v) {
		return "", nil
	}
	// base64 and hex write the text that Set reads, so that help and a
	// config file write what the command line takes
	if b, ok := any(val.v).([]byte); ok {
		switch val.typ {
		case Base64T:
			return base64.StdEncoding.EncodeToString(b), nil
		case HexT:
			return hex.EncodeToString(b), nil
		}
	}
	v, err := as[string](val.v, layout(val.v))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}
	if s, ok := v.(string); ok {
		return s, nil
	}
	return "", fmt.Errorf("%w: %T->string", ErrInvalidConversion, v)
}

func (val *anyVal[T]) String() string {
	s, _ := val.Get()
	return s
}

// NewTime returns a Value func for a [FormattedTime] value.
func NewTime(typ Type, layout string) func() (Value, error) {
	return func() (Value, error) {
		val := &anyVal[FormattedTime]{
			typ: typ,
			v:   FormattedTime{layout: layout},
		}
		if val.typ == "" {
			val.typ = TimestampT
		}
		if val.v.layout == "" {
			val.v.layout = DefaultLayout
		}
		return val, nil
	}
}

// sliceVal is a slice value.
type sliceVal struct {
	typ   Type
	v     []Value
	set   bool
	valid func(any) error
	split func(string) []string
}

// NewSlice creates a slice value of type.
func NewSlice(typ Type) Value {
	return &sliceVal{
		typ: typ,
		split: func(s string) []string {
			return SplitBy(s, ',')
		},
	}
}

// NewArray creates a slice value of type.
func NewArray(typ Type) Value {
	return &sliceVal{
		typ: typ,
	}
}

func (val *sliceVal) Type() Type {
	return "[]" + val.typ
}

func (val *sliceVal) Val() any {
	return val.v
}

func (val *sliceVal) Get() (string, error) {
	return val.String(), nil
}

func (val *sliceVal) SetSet(set bool) {
	val.set = set
}

func (val *sliceVal) WasSet() bool {
	return val.set
}

func (val *sliceVal) Set(s string) error {
	var strs []string
	if val.split != nil {
		strs = val.split(s)
	} else {
		strs = []string{s}
	}
	for i, str := range strs {
		v, err := val.typ.New()
		if err != nil {
			return err
		}
		setValid(v, val.valid)
		switch err := v.Set(str); {
		case err != nil && 1 < len(strs):
			return fmt.Errorf("set %d: %w", i+1, err)
		case err != nil:
			return err
		}
		val.v = append(val.v, v)
	}
	return nil
}

func (val *sliceVal) String() string {
	s := make([]string, len(val.v))
	for i, v := range val.v {
		s[i] = toString[string](v)
	}
	return "[" + strings.Join(s, " ") + "]"
}

// SetValid sets the valid func.
func (val *sliceVal) SetValid(valid func(any) error) {
	val.valid = valid
}

// SetSplit sets the split func.
func (val *sliceVal) SetSplit(split func(string) []string) {
	val.split = split
}

// Index returns the i'th variable from the slice.
func (val *sliceVal) Index(i int) Value {
	return val.v[i]
}

// Len returns the slice length.
func (val *sliceVal) Len() int {
	return len(val.v)
}

// mapVal is a map value.
type mapVal struct {
	key   Type
	typ   Type
	set   bool
	v     valueMap
	valid func(string) error
	split func(string) []string
}

// NewMap creates a map value of type.
func NewMap(key, typ Type) (Value, error) {
	val := &mapVal{
		key: key,
		typ: typ,
		split: func(s string) []string {
			return SplitBy(s, ',')
		},
	}
	var err error
	if val.v, err = makeMap(val.key, val.typ); err != nil {
		return nil, err
	}
	return val, nil
}

func (val *mapVal) Type() Type {
	return "map[" + val.key + "]" + val.typ
}

func (val *mapVal) Val() any {
	return val.v
}

func (val *mapVal) SetSet(set bool) {
	val.set = set
}

func (val *mapVal) WasSet() bool {
	return val.set
}

func (val *mapVal) Set(s string) error {
	var strs []string
	if val.split != nil {
		strs = val.split(s)
	} else {
		strs = []string{s}
	}
	for i, str := range strs {
		switch err := val.v.Set(str); {
		case err != nil && 1 < len(strs):
			return fmt.Errorf("set %d: %w", i, err)
		case err != nil:
			return err
		}
	}
	return nil
}

func (val *mapVal) String() string {
	return val.v.String()
}

func (val *mapVal) Get() (string, error) {
	return val.v.String(), nil
}

// SetValid sets the valid func.
func (val *mapVal) SetValid(valid func(string) error) {
	val.valid = valid
}

// SetSplit sets the split func.
func (val *mapVal) SetSplit(split func(string) []string) {
	val.split = split
}

type valueMap interface {
	Set(s string) error
	String() string
	Keys() []any
	Get(any) Value
}

// makeMap makes a map for the key and type.
func makeMap(key, typ Type) (valueMap, error) {
	switch key {
	case StringT:
		return newValueMap[string](typ), nil
	case Int64T:
		return newValueMap[int64](typ), nil
	case Int32T:
		return newValueMap[int32](typ), nil
	case Int16T:
		return newValueMap[int16](typ), nil
	case Int8T:
		return newValueMap[int8](typ), nil
	case IntT:
		return newValueMap[int](typ), nil
	case Uint64T:
		return newValueMap[uint64](typ), nil
	case Uint32T:
		return newValueMap[uint32](typ), nil
	case Uint16T:
		return newValueMap[uint16](typ), nil
	case Uint8T:
		return newValueMap[uint8](typ), nil
	case UintT:
		return newValueMap[uint](typ), nil
	case Float64T:
		return newValueMap[float64](typ), nil
	case Float32T:
		return newValueMap[float32](typ), nil
	}
	return nil, fmt.Errorf("%w: bad map key type %s", ErrInvalidType, key)
}

// valMap wraps a map.
type valMap[K cmp.Ordered] struct {
	typ   Type
	valid func(any) error
	v     map[K]Value
}

// newValueMap creates a new value map.
func newValueMap[K cmp.Ordered](typ Type) valueMap {
	return &valMap[K]{
		typ: typ,
	}
}

// SetValid sets the valid func for the value map.
func (val *valMap[K]) SetValid(valid func(any) error) {
	val.valid = valid
}

func (val *valMap[K]) Set(s string) error {
	if val.v == nil {
		val.v = make(map[K]Value)
	}
	keystr, value, ok := strings.Cut(s, "=")
	if !ok || keystr == "" {
		return fmt.Errorf("%w %q: %s", ErrInvalidValue, s, "missing map key")
	}
	key, err := as[K](keystr, "")
	if err != nil {
		return fmt.Errorf("bad map key: %q: %w", keystr, err)
	}
	k, ok := key.(K)
	if !ok {
		return fmt.Errorf("%w: string->%T", ErrInvalidConversion, k)
	}
	v, ok := val.v[k]
	if !ok {
		if v, err = val.typ.New(); err != nil {
			return err
		}
		setValid(v, val.valid)
	}
	if err := v.Set(value); err != nil {
		return err
	}
	val.v[k] = v
	return nil
}

func (val valMap[K]) String() string {
	s := make([]string, len(val.v))
	for i, k := range sortedKeys(val.v) {
		value, _ := val.v[k].Get()
		s[i] = toString[string](k) + ":" + value
	}
	return "[" + strings.Join(s, " ") + "]"
}

func (val valMap[K]) Keys() []any {
	keys := make([]any, len(val.v))
	for i, k := range sortedKeys(val.v) {
		keys[i] = k
	}
	return keys
}

func (val valMap[K]) Get(key any) Value {
	if k, ok := key.(K); ok {
		return val.v[k]
	}
	return nil
}

// sortedKeys returns the keys of m in order. It compares the keys with < in
// its own func, and does not call slices.Sorted, because TinyGo 0.45.0
// compiles cmp.Less for the uint32 keys of a map flag with a bad call, and
// fails with "verification error after compiling package". A float key that
// is NaN has no place in the order, where cmp.Less put it first.
//
// TODO: use slices.Sorted(maps.Keys(m)) again when TinyGo compiles it.
func sortedKeys[K cmp.Ordered](m map[K]Value) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b K) int {
		switch {
		case a < b:
			return -1
		case b < a:
			return 1
		}
		return 0
	})
	return keys
}

// Binder is the interface for binding values.
type Binder interface {
	Bind(string) error
	SetSet(bool)
}

// bindVal is a reflection bound value.
type bindVal struct {
	v     reflect.Value
	set   *bool
	split func(string) []string
}

// NewBindRef binds [reflect.Value] value and its set flag.
func NewBindRef(value reflect.Value, set *bool) (Binder, error) {
	switch {
	case value.Kind() != reflect.Pointer, value.IsNil():
		return nil, fmt.Errorf("%w: not a pointer or is nil", ErrInvalidValue)
	}
	return &bindVal{
		v:   value,
		set: set,
	}, nil
}

// NewBind binds a value and its set flag.
func NewBind[T *E, E any](v T, set *bool) (Binder, error) {
	return NewBindRef(reflect.ValueOf(v), set)
}

// SetSplit sets the split func.
func (val *bindVal) SetSplit(split func(string) []string) {
	val.split = split
}

func (val *bindVal) Get() any {
	return val.v.Elem().Interface()
}

// String satisfies the [fmt.Formatter] interface.
//
// Helps with friendlier error messages.
func (val *bindVal) String() string {
	return val.v.Type().String()
}

// SetSet satisfies the [Binder] interface.
func (val *bindVal) SetSet(set bool) {
	if val.set != nil {
		*val.set = set
	}
}

// Bind satisfies the [Binder] interface.
func (val *bindVal) Bind(s string) error {
	if ok, err := unmarshalInto(val.v, s); ok {
		return err
	}
	typ := val.v.Elem().Type()
	switch typ.Kind() {
	case reflect.Slice:
		if typ.Elem().Kind() == reflect.Uint8 {
			// a []byte takes the bytes of s
			return asValue(val.v, s)
		}
		return val.sliceSet(s)
	case reflect.Map:
		return val.mapSet(s)
	case reflect.Pointer:
		v, err := asUnmarshal(reflectType(typ), s)
		if err != nil {
			return err
		}
		reflect.Indirect(val.v).Set(reflect.ValueOf(v))
		return nil
	}
	return asValue(val.v, s)
}

// BindVal binds the value that a flag parsed, such as a [time.Duration], a
// count or the [FormattedTime] of a date. [Vars] calls it in place of
// [bindVal.Bind] for a flag that is not a slice, an array or a map, so that
// the bound variable gets the value of the flag and not its text.
func (val *bindVal) BindVal(v any) error {
	el := val.v.Elem()
	if rv := reflect.ValueOf(v); rv.IsValid() && rv.Type().AssignableTo(el.Type()) {
		el.Set(rv)
		return nil
	}
	return asValue(val.v, v)
}

// sliceSet sets value on slice.
func (val *bindVal) sliceSet(s string) error {
	var values []string
	if val.split != nil {
		values = val.split(s)
	} else {
		values = []string{s}
	}
	typ := val.v.Elem().Type().Elem()
	for _, str := range values {
		v := reflect.New(typ)
		if err := asValue(v, str); err != nil {
			return err
		}
		reflect.Indirect(val.v).Set(reflect.Append(val.v.Elem(), reflect.Indirect(v)))
	}
	return nil
}

// mapSet sets value on map.
func (val *bindVal) mapSet(s string) error {
	var values []string
	if val.split != nil {
		values = val.split(s)
	} else {
		values = []string{s}
	}
	typ := val.v.Elem().Type()
	for _, str := range values {
		key, value, ok := strings.Cut(str, "=")
		if !ok || key == "" {
			return ErrInvalidValue
		}
		// create map if nil
		if val.v.Elem().IsNil() {
			reflect.Indirect(val.v).Set(reflect.MakeMap(typ))
		}
		// create key
		k := reflect.New(typ.Key())
		if err := asValue(k, key); err != nil {
			return err
		}
		// create value
		v := reflect.New(typ.Elem())
		if err := asValue(v, value); err != nil {
			return err
		}
		reflect.Indirect(val.v).SetMapIndex(reflect.Indirect(k), reflect.Indirect(v))
	}
	return nil
}

// hookVal is a hook func.
type hookVal struct {
	typ   Type
	ctx   *Context
	set   bool
	valid func(any) error
	v     func(*Context, string) error
}

// newHook creates a new hook for the func f in v.
func newHook(ctx *Context, v any) (Value, error) {
	val := &hookVal{
		typ: HookT,
		ctx: ctx,
	}
	switch f := v.(type) {
	case func(*Context, string) error:
		val.v = f
	case func(*Context, string):
		val.v = func(ctx *Context, s string) error {
			f(ctx, s)
			return nil
		}
	case func(*Context) error:
		val.v = func(ctx *Context, _ string) error {
			return f(ctx)
		}
	case func(*Context):
		val.v = func(ctx *Context, _ string) error {
			f(ctx)
			return nil
		}
	case func(context.Context) error:
		val.v = func(ctx *Context, _ string) error {
			return f(WithContext(DefaultContext, ctx))
		}
	case func(context.Context):
		val.v = func(ctx *Context, _ string) error {
			f(WithContext(DefaultContext, ctx))
			return nil
		}
	case func(string) error:
		val.v = func(_ *Context, s string) error {
			return f(s)
		}
	case func(string):
		val.v = func(_ *Context, s string) error {
			f(s)
			return nil
		}
	case func() error:
		val.v = func(*Context, string) error {
			return f()
		}
	case func():
		val.v = func(*Context, string) error {
			f()
			return nil
		}
	default:
		return nil, fmt.Errorf("%w: invalid hook func %T", ErrInvalidValue, v)
	}
	return val, nil
}

func (val *hookVal) Type() Type {
	return val.typ
}

func (val *hookVal) Val() any {
	return val.v
}

func (val *hookVal) SetSet(set bool) {
	val.set = set
}

func (val *hookVal) WasSet() bool {
	return val.set
}

// SetValid sets the valid func, which checks the value of the hook against
// the allowed values of the flag, such as from [Valid], before the hook runs
// (D51).
func (val *hookVal) SetValid(valid func(any) error) {
	val.valid = valid
}

func (val *hookVal) Set(s string) error {
	if val.valid != nil {
		if err := val.valid(s); err != nil {
			return err
		}
	}
	return val.v(val.ctx, s)
}

func (val *hookVal) Get() (string, error) {
	return "(hook)", nil
}

func (val *hookVal) String() string {
	return "(hook)"
}

// marshalVal is a value of a type that [registerUnmarshal] found with
// reflect, whose pointer reads its own text with UnmarshalText,
// UnmarshalBinary or Set. Its value is always a pointer.
type marshalVal struct {
	typ   Type
	valid func(any) error
	set   bool
	v     any
}

func (val *marshalVal) Type() Type {
	return val.typ
}

func (val *marshalVal) Val() any {
	return val.v
}

func (val *marshalVal) SetSet(set bool) {
	val.set = set
}

func (val *marshalVal) WasSet() bool {
	return val.set
}

func (val *marshalVal) SetValid(valid func(any) error) {
	val.valid = valid
}

func (val *marshalVal) Set(s string) error {
	// a type with a Set method, as a [flag.Value] has, sets the same value
	// each time, so that a type that appends keeps each value
	if _, ok := typeLookup(typeSetNews, val.typ); ok && val.v != nil {
		if err := val.v.(setter).Set(s); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidValue, err)
		}
		if val.valid != nil {
			return val.valid(val.v)
		}
		return nil
	}
	v, err := asUnmarshal(val.typ, s)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}
	if val.valid != nil {
		if err := val.valid(v); err != nil {
			return err
		}
	}
	val.v = v
	return nil
}

func (val *marshalVal) Get() (string, error) {
	var b []byte
	var err error
	switch v := val.v.(type) {
	case nil:
		return "", nil
	case encoding.TextMarshaler:
		b, err = v.MarshalText()
	case encoding.BinaryMarshaler:
		b, err = v.MarshalBinary()
	case fmt.Stringer:
		return v.String(), nil
	default:
		return fmt.Sprint(reflect.Indirect(reflect.ValueOf(v))), nil
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidValue, err)
	}
	return string(b), nil
}

func (val *marshalVal) String() string {
	s, _ := val.Get()
	return s
}

// FormattedTime wraps a time value with a specific layout.
type FormattedTime struct {
	layout string
	v      time.Time
}

// Layout returns the layout.
func (val FormattedTime) Layout() string {
	return val.layout
}

// Time returns the time value.
func (val FormattedTime) Time() time.Time {
	return val.v
}

// Set sets parses the time value from the string.
func (val *FormattedTime) Set(s string) error {
	var err error
	val.v, err = time.Parse(val.layout, s)
	return err
}

// Format formats the time value as the provided layout.
func (val FormattedTime) Format(layout string) string {
	return val.v.Format(layout)
}

// String satisfies the [fmt.Stringer] interface.
func (val FormattedTime) String() string {
	return val.v.Format(val.layout)
}

// IsValid returns true when the time is not zero.
func (val FormattedTime) IsValid() bool {
	return !val.v.IsZero()
}

// inc increments the value.
func inc(val any, delta uint64) {
	if v, ok := val.(*uint64); ok {
		atomic.AddUint64(v, delta)
	}
}

// invalid returns true if the value is invalid.
func invalid(val any) bool {
	switch v := val.(type) {
	case interface{ IsValid() bool }:
		// netip.{Addr,AddrPort,Prefix} and FormattedTime
		return !v.IsValid()
	case interface{ IsZero() bool }:
		return v.IsZero()
	}
	return false
}

// valid creates a validator func for the provided values.
func valid[T cmp.Ordered](values ...T) func(any) error {
	return func(val any) error {
		switch v, err := as[T](val, layout(val)); {
		case err != nil:
			return err
		case !slices.Contains(values, v.(T)):
			return ErrInvalidValue
		}
		return nil
	}
}

// layout returns the layout for the value.
func layout(val any) string {
	if v, ok := val.(interface{ Layout() string }); ok {
		return v.Layout()
	}
	return ""
}
