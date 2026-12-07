// Package tuning reads and writes the numbers of a struct by the name of each, so that a
// number that tunes the game can be changed by a file, a line typed in the console, or a flag,
// and not only by editing the code. It knows nothing of what the numbers are for.
//
// The struct is a struct of numbers and of structs of numbers. A number is a float32, float64,
// int, int32, or int64 field, and its path is the names of the fields from the top, in snake
// case, joined with dots: the field DustDensity of the field Motes is "motes.dust_density". A
// field that is not exported, or is not a number or a struct, has no path. The paths of a
// struct are in the order of its fields, so nothing here depends on the order of a map.
package tuning

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ErrUnknownPath is returned for a path that no number of the struct has.
var ErrUnknownPath = errors.New("no such number")

// Paths returns the path of every number of the struct that v points to, in the order of its
// fields.
func Paths(v any) []string {
	var paths []string
	walk(reflect.Indirect(reflect.ValueOf(v)), "", func(path string, _ reflect.Value) {
		paths = append(paths, path)
	})

	return paths
}

// Get returns the number at a path of the struct that v points to.
func Get(v any, path string) (float64, error) {
	field, err := find(v, path)
	if err != nil {
		return 0, err
	}

	if field.CanFloat() {
		return field.Float(), nil
	}

	return float64(field.Int()), nil
}

// Format returns the number at a path of the struct that v points to as text: as many digits
// as tell it from the numbers next to it in its own type, so that a float32 of 2.2 is "2.2" and
// not what a float64 would need to hold it.
func Format(v any, path string) (string, error) {
	field, err := find(v, path)
	if err != nil {
		return "", err
	}

	switch {
	case field.Kind() == reflect.Float32:
		return strconv.FormatFloat(field.Float(), 'g', -1, 32), nil
	case field.CanFloat():
		return strconv.FormatFloat(field.Float(), 'g', -1, 64), nil
	}

	return strconv.FormatInt(field.Int(), 10), nil
}

// Set changes the number at a path of the struct that v points to. It is an error for a path
// that is not one, a value that is not finite, a whole number's field given a value that is
// not whole, and a value out of the range of the field, and the struct is as it was.
func Set(v any, path string, value float64) error {
	field, err := find(v, path)
	if err != nil {
		return err
	}

	return assign(field, path, value)
}

// Overlay sets every number that a JSON object names, in the shape of the struct that v
// points to: {"motes": {"dust_density": 3}} sets "motes.dust_density". A number that the
// object leaves out is as it was. It is an error for a name that is not a field, a value that
// is not a number where a number is, or an object where it is not, or any error of Set, and
// then nothing is changed.
func Overlay(v any, data []byte) error {
	target := reflect.ValueOf(v)
	if target.Kind() != reflect.Pointer || target.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("tuning: %T is not a pointer to a struct", v)
	}

	// The struct is only numbers and structs, so a copy of it holds nothing in common with it
	copied := reflect.New(target.Elem().Type())
	copied.Elem().Set(target.Elem())

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		return fmt.Errorf("tuning: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("tuning: there is more after the object")
	}

	if err := overlay(copied.Elem(), "", object); err != nil {
		return err
	}

	target.Elem().Set(copied.Elem())
	return nil
}

// Closest returns up to n paths of the struct that v points to that are nearest the given
// one, nearest first, so that a typo can be answered with what was meant. A path that has the
// given text in it comes before one that has not.
func Closest(v any, path string, n int) []string {
	type candidate struct {
		path     string
		contains bool
		distance int
	}

	var candidates []candidate
	for _, known := range Paths(v) {
		candidates = append(candidates, candidate{known, path != "" && strings.Contains(known, path), distance(known, path)})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].contains != candidates[j].contains {
			return candidates[i].contains
		}

		return candidates[i].distance < candidates[j].distance
	})

	var closest []string
	for _, c := range candidates[:min(n, len(candidates))] {
		closest = append(closest, c.path)
	}

	return closest
}

// walk calls visit with the path and value of every number of a struct, in the order of its
// fields. prefix is the path of the struct itself.
func walk(value reflect.Value, prefix string, visit func(path string, field reflect.Value)) {
	if value.Kind() != reflect.Struct {
		return
	}

	for i := range value.NumField() {
		info := value.Type().Field(i)
		if !info.IsExported() {
			continue
		}

		path := snake(info.Name)
		if prefix != "" {
			path = prefix + "." + path
		}

		switch field := value.Field(i); field.Kind() {
		case reflect.Struct:
			walk(field, path, visit)
		case reflect.Float32, reflect.Float64, reflect.Int, reflect.Int32, reflect.Int64:
			visit(path, field)
		}
	}
}

// find returns the settable number at a path of the struct that v points to.
func find(v any, path string) (reflect.Value, error) {
	target := reflect.ValueOf(v)
	if target.Kind() != reflect.Pointer || target.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("tuning: %T is not a pointer to a struct", v)
	}

	var found reflect.Value
	walk(target.Elem(), "", func(known string, field reflect.Value) {
		if known == path {
			found = field
		}
	})

	if !found.IsValid() {
		return reflect.Value{}, fmt.Errorf("%w: %q", ErrUnknownPath, path)
	}

	return found, nil
}

// overlay sets the numbers that an object names in a struct, and says where it is if it
// cannot. Names are taken in order so that the first error is the same every time.
func overlay(value reflect.Value, prefix string, object map[string]any) error {
	names := make([]string, 0, len(object))
	for name := range object {
		names = append(names, name)
	}
	sort.Strings(names)

	fields := map[string]reflect.Value{}
	for i := range value.NumField() {
		if info := value.Type().Field(i); info.IsExported() {
			fields[snake(info.Name)] = value.Field(i)
		}
	}

	for _, name := range names {
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}

		field, ok := fields[name]
		if !ok || !isTuned(field) {
			return fmt.Errorf("%w: %q", ErrUnknownPath, path)
		}

		if field.Kind() == reflect.Struct {
			nested, ok := object[name].(map[string]any)
			if !ok {
				return fmt.Errorf("tuning: %q is a group of numbers, and is not an object", path)
			}
			if err := overlay(field, path, nested); err != nil {
				return err
			}

			continue
		}

		number, ok := object[name].(json.Number)
		if !ok {
			return fmt.Errorf("tuning: %q is a number, and is not given as one", path)
		}

		parsed, err := strconv.ParseFloat(number.String(), 64)
		if err != nil {
			return fmt.Errorf("tuning: %q: %w", path, err)
		}
		if err := assign(field, path, parsed); err != nil {
			return err
		}
	}

	return nil
}

// isTuned returns true for a field that has a path, or has paths below it.
func isTuned(field reflect.Value) bool {
	switch field.Kind() {
	case reflect.Struct, reflect.Float32, reflect.Float64, reflect.Int, reflect.Int32, reflect.Int64:
		return true
	}

	return false
}

// assign sets a number field, and returns an error and leaves it as it was for a value that
// it cannot hold.
func assign(field reflect.Value, path string, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("tuning: %q cannot be %v", path, value)
	}

	if field.CanFloat() {
		if field.OverflowFloat(value) {
			return fmt.Errorf("tuning: %q cannot be %v: it is out of range", path, value)
		}

		field.SetFloat(value)
		return nil
	}

	if value != math.Trunc(value) {
		return fmt.Errorf("tuning: %q is a whole number, and cannot be %v", path, value)
	}
	// 2^63 is the first float64 an int64 cannot hold, and -2^63 the last it can
	if value >= 1<<63 || value < -(1<<63) || field.OverflowInt(int64(value)) {
		return fmt.Errorf("tuning: %q cannot be %v: it is out of range", path, value)
	}

	field.SetInt(int64(value))
	return nil
}

// snake returns a field name in snake case: DustDensity is dust_density, and WindMax is
// wind_max. A run of capitals is a word, so HTTPPort is http_port.
func snake(name string) string {
	runes := []rune(name)

	var out strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 {
			previous := runes[i-1]
			if unicode.IsLower(previous) || unicode.IsDigit(previous) || unicode.IsUpper(previous) && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
				out.WriteByte('_')
			}
		}

		out.WriteRune(unicode.ToLower(r))
	}

	return out.String()
}

// distance returns the number of single-character changes that make one text the other.
func distance(a, b string) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}

	for i := 1; i <= len(a); i++ {
		current := make([]int, len(b)+1)
		current[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
		}

		previous = current
	}

	return previous[len(b)]
}
