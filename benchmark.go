package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"
)

// ============================================================================
// Type Definitions (Similar to bulwarkauth)
// ============================================================================

type Profile struct {
	Bio    string
	Avatar string
}

type Token struct {
	ID        string
	UserID    string
	Type      string
	ExpiresAt time.Time
	Claims    map[string]interface{}
}

func (t Token) DeepCopyManual() Token {
	copy := t
	if t.Claims != nil {
		copy.Claims = make(map[string]interface{})
		for k, v := range t.Claims {
			copy.Claims[k] = v
		}
	}
	return copy
}

type User struct {
	ID        string
	Email     string
	Name      string
	Profile   *Profile
	Tags      []string
	Metadata  map[string]string
	Verified  bool
	CreatedAt time.Time
}

func (u User) DeepCopyManual() User {
	copy := u
	if u.Profile != nil {
		p := *u.Profile
		copy.Profile = &p
	}
	if u.Tags != nil {
		copy.Tags = make([]string, len(u.Tags))
		copy.Tags = append([]string{}, u.Tags...)
	}
	if u.Metadata != nil {
		copy.Metadata = make(map[string]string)
		for k, v := range u.Metadata {
			copy.Metadata[k] = v
		}
	}
	return copy
}

type Device struct {
	ID        string
	UserID    string
	TrustedAt time.Time
}

func (d Device) DeepCopyManual() Device {
	return d // No pointers, simple copy is fine
}

// ============================================================================
// Reflection-based Deep Copy (mimics ontehfritz/deepcopy library)
// ============================================================================

func deepCopyReflection(src interface{}) interface{} {
	if src == nil {
		return nil
	}

	srcVal := reflect.ValueOf(src)
	return deepCopyValue(srcVal).Interface()
}

func deepCopyValue(src reflect.Value) reflect.Value {
	if !src.IsValid() {
		return src
	}

	switch src.Kind() {
	case reflect.Ptr:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}
		dst := reflect.New(src.Elem().Type())
		dst.Elem().Set(deepCopyValue(src.Elem()))
		return dst

	case reflect.Struct:
		dst := reflect.New(src.Type()).Elem()
		for i := 0; i < src.NumField(); i++ {
			field := src.Field(i)
			if field.CanSet() {
				dst.Field(i).Set(deepCopyValue(field))
			} else {
				// For unexported fields, copy the value directly
				dst.Field(i).Set(field)
			}
		}
		return dst

	case reflect.Slice:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}
		dst := reflect.MakeSlice(src.Type(), src.Len(), src.Cap())
		for i := 0; i < src.Len(); i++ {
			dst.Index(i).Set(deepCopyValue(src.Index(i)))
		}
		return dst

	case reflect.Map:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}
		dst := reflect.MakeMap(src.Type())
		for _, key := range src.MapKeys() {
			val := src.MapIndex(key)
			dst.SetMapIndex(key, deepCopyValue(val))
		}
		return dst

	default:
		// For basic types (int, string, bool, etc.), return as is
		return src
	}
}

// ============================================================================
// JSON Deep Copy
// ============================================================================

func deepCopyJSON(src interface{}) interface{} {
	data, _ := json.Marshal(src)
	var dst interface{}
	json.Unmarshal(data, &dst)
	return dst
}

func deepCopyJSONTyped(src interface{}, dst interface{}) {
	data, _ := json.Marshal(src)
	json.Unmarshal(data, dst)
}

// ============================================================================
// GOB Deep Copy
// ============================================================================

func deepCopyGOB(src interface{}, dst interface{}) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	dec := gob.NewDecoder(&buf)
	enc.Encode(src)
	dec.Decode(dst)
}

// ============================================================================
// Benchmarks for Token (simpler struct)
// ============================================================================

func BenchmarkToken_ManualDeepCopy(b *testing.B) {
	token := Token{
		ID:        "token-123",
		UserID:    "user-456",
		Type:      "access",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Claims: map[string]interface{}{
			"sub": "user-456",
			"iss": "bulwark",
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(15 * time.Minute).Unix(),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = token.DeepCopyManual()
	}
}

func BenchmarkToken_ReflectionDeepCopy(b *testing.B) {
	token := Token{
		ID:        "token-123",
		UserID:    "user-456",
		Type:      "access",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Claims: map[string]interface{}{
			"sub": "user-456",
			"iss": "bulwark",
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(15 * time.Minute).Unix(),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepCopyReflection(token)
	}
}

func BenchmarkToken_JSONDeepCopy(b *testing.B) {
	token := Token{
		ID:        "token-123",
		UserID:    "user-456",
		Type:      "access",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Claims: map[string]interface{}{
			"sub": "user-456",
			"iss": "bulwark",
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(15 * time.Minute).Unix(),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy Token
		deepCopyJSONTyped(token, &copy)
	}
}

func BenchmarkToken_GOBDeepCopy(b *testing.B) {
	token := Token{
		ID:        "token-123",
		UserID:    "user-456",
		Type:      "access",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Claims: map[string]interface{}{
			"sub": "user-456",
			"iss": "bulwark",
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(15 * time.Minute).Unix(),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy Token
		deepCopyGOB(token, &copy)
	}
}

// ============================================================================
// Benchmarks for User (complex struct with pointers)
// ============================================================================

func BenchmarkUser_ManualDeepCopy(b *testing.B) {
	user := User{
		ID:        "user-456",
		Email:     "alice@example.com",
		Name:      "Alice",
		Profile:   &Profile{Bio: "Software Engineer", Avatar: "https://example.com/avatar.jpg"},
		Tags:      []string{"go", "rust", "python", "typescript"},
		Metadata:  map[string]string{"role": "admin", "team": "backend", "level": "senior"},
		Verified:  true,
		CreatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = user.DeepCopyManual()
	}
}

func BenchmarkUser_ReflectionDeepCopy(b *testing.B) {
	user := User{
		ID:        "user-456",
		Email:     "alice@example.com",
		Name:      "Alice",
		Profile:   &Profile{Bio: "Software Engineer", Avatar: "https://example.com/avatar.jpg"},
		Tags:      []string{"go", "rust", "python", "typescript"},
		Metadata:  map[string]string{"role": "admin", "team": "backend", "level": "senior"},
		Verified:  true,
		CreatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepCopyReflection(user)
	}
}

func BenchmarkUser_JSONDeepCopy(b *testing.B) {
	user := User{
		ID:        "user-456",
		Email:     "alice@example.com",
		Name:      "Alice",
		Profile:   &Profile{Bio: "Software Engineer", Avatar: "https://example.com/avatar.jpg"},
		Tags:      []string{"go", "rust", "python", "typescript"},
		Metadata:  map[string]string{"role": "admin", "team": "backend", "level": "senior"},
		Verified:  true,
		CreatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy User
		deepCopyJSONTyped(user, &copy)
	}
}

func BenchmarkUser_GOBDeepCopy(b *testing.B) {
	user := User{
		ID:        "user-456",
		Email:     "alice@example.com",
		Name:      "Alice",
		Profile:   &Profile{Bio: "Software Engineer", Avatar: "https://example.com/avatar.jpg"},
		Tags:      []string{"go", "rust", "python", "typescript"},
		Metadata:  map[string]string{"role": "admin", "team": "backend", "level": "senior"},
		Verified:  true,
		CreatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy User
		deepCopyGOB(user, &copy)
	}
}

// ============================================================================
// Benchmarks for Device (simple struct, no pointers)
// ============================================================================

func BenchmarkDevice_ManualDeepCopy(b *testing.B) {
	device := Device{
		ID:        "device-789",
		UserID:    "user-456",
		TrustedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = device.DeepCopyManual()
	}
}

func BenchmarkDevice_ReflectionDeepCopy(b *testing.B) {
	device := Device{
		ID:        "device-789",
		UserID:    "user-456",
		TrustedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepCopyReflection(device)
	}
}

func BenchmarkDevice_JSONDeepCopy(b *testing.B) {
	device := Device{
		ID:        "device-789",
		UserID:    "user-456",
		TrustedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy Device
		deepCopyJSONTyped(device, &copy)
	}
}

func BenchmarkDevice_GOBDeepCopy(b *testing.B) {
	device := Device{
		ID:        "device-789",
		UserID:    "user-456",
		TrustedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var copy Device
		deepCopyGOB(device, &copy)
	}
}

// ============================================================================
// Comparison Table (run manually to print)
// ============================================================================

func ExampleComparisonTable(b *testing.B) {

	fmt.Println("DEEPCOPY BENCHMARK COMPARISON")

	token := Token{
		ID:        "token-123",
		UserID:    "user-456",
		Type:      "access",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Claims: map[string]interface{}{
			"sub": "user-456",
			"iss": "bulwark",
			"iat": time.Now().Unix(),
		},
	}

	user := User{
		ID:        "user-456",
		Email:     "alice@example.com",
		Name:      "Alice",
		Profile:   &Profile{Bio: "Engineer", Avatar: "url"},
		Tags:      []string{"go", "rust", "python"},
		Metadata:  map[string]string{"role": "admin", "team": "backend"},
		Verified:  true,
		CreatedAt: time.Now(),
	}

	device := Device{
		ID:        "device-789",
		UserID:    "user-456",
		TrustedAt: time.Now(),
	}

	fmt.Println("\nTOKEN (Simple struct with map):")
	fmt.Println("  Manual:     ", benchSingle(func() { token.DeepCopyManual() }, 10000))
	fmt.Println("  Reflection: ", benchSingle(func() { deepCopyReflection(token) }, 10000))
	fmt.Println("  JSON:       ", benchSingle(func() { var c Token; deepCopyJSONTyped(token, &c) }, 10000))
	fmt.Println("  GOB:        ", benchSingle(func() { var c Token; deepCopyGOB(token, &c) }, 10000))

	fmt.Println("\nUSER (Complex struct with pointers, slice, map):")
	fmt.Println("  Manual:     ", benchSingle(func() { user.DeepCopyManual() }, 10000))
	fmt.Println("  Reflection: ", benchSingle(func() { deepCopyReflection(user) }, 10000))
	fmt.Println("  JSON:       ", benchSingle(func() { var c User; deepCopyJSONTyped(user, &c) }, 10000))
	fmt.Println("  GOB:        ", benchSingle(func() { var c User; deepCopyGOB(user, &c) }, 10000))

	fmt.Println("\nDEVICE (Simple struct, no pointers):")
	fmt.Println("  Manual:     ", benchSingle(func() { device.DeepCopyManual() }, 10000))
	fmt.Println("  Reflection: ", benchSingle(func() { deepCopyReflection(device) }, 10000))
	fmt.Println("  JSON:       ", benchSingle(func() { var c Device; deepCopyJSONTyped(device, &c) }, 10000))
	fmt.Println("  GOB:        ", benchSingle(func() { var c Device; deepCopyGOB(device, &c) }, 10000))
}

func benchSingle(fn func(), iterations int) string {
	start := time.Now()
	for i := 0; i < iterations; i++ {
		fn()
	}
	elapsed := time.Since(start)
	perOp := elapsed.Nanoseconds() / int64(iterations)
	return fmt.Sprintf("%d ns/op (%v total for %d ops)", perOp, elapsed, iterations)
}
