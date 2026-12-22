package smitebrain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// decodeJSON reads one JSON document into dst, a pointer.
//
// encoding/json leaves a missing field at its zero value and matches keys
// without regard to case, so a body of the wrong shape can pass for real
// data. This reads the same `json` tags but is strict about what the types
// say:
//
//   - A field must be present, unless it is a pointer or is tagged
//     `api:"optional"` or `api:"nullable"`.
//   - Null is accepted only for a pointer or a field tagged `api:"nullable"`,
//     which it leaves nil.
//   - Keys match exactly, and a known key may not repeat.
//   - Integers may not be negative or have a fraction, since the API has no
//     such counts, IDs or positions.
//
// Unknown keys are ignored, because the API may add fields.
func decodeJSON(body []byte, dst any) error {
	if !utf8.Valid(body) {
		return errors.New("the body is not UTF-8")
	}
	d := decoder{json.NewDecoder(bytes.NewReader(body))}
	d.UseNumber()
	if err := d.value(reflect.ValueOf(dst).Elem()); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("there is more text after the JSON value")
	}
	return nil
}

type decoder struct{ *json.Decoder }

// next returns the next token of a document that must not end here.
func (d decoder) next() (json.Token, error) {
	token, err := d.Token()
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return token, err
}

// value reads the next JSON value into v.
func (d decoder) value(v reflect.Value) error {
	token, err := d.next()
	if err != nil {
		return err
	}
	return d.from(token, v)
}

// from reads the JSON value that starts with token into v.
func (d decoder) from(token json.Token, v reflect.Value) error {
	if v.Kind() == reflect.Pointer {
		if token == nil {
			v.SetZero()
			return nil
		}
		v.Set(reflect.New(v.Type().Elem()))
		return d.from(token, v.Elem())
	}
	if token == nil {
		return errors.New("null is not expected here")
	}
	switch v.Kind() {
	case reflect.String:
		if text, ok := token.(string); ok {
			v.SetString(text)
			return nil
		}
	case reflect.Bool:
		if flag, ok := token.(bool); ok {
			v.SetBool(flag)
			return nil
		}
	case reflect.Int, reflect.Int64:
		if number, ok := token.(json.Number); ok {
			whole, err := strconv.ParseUint(number.String(), 10, v.Type().Bits()-1)
			if err != nil {
				return fmt.Errorf("%s is not a whole number in range", number)
			}
			v.SetInt(int64(whole))
			return nil
		}
	case reflect.Float64:
		if number, ok := token.(json.Number); ok {
			float, err := number.Float64()
			if err != nil {
				return fmt.Errorf("%s is not a number in range", number)
			}
			v.SetFloat(float)
			return nil
		}
	case reflect.Slice:
		if token == json.Delim('[') {
			return d.slice(v)
		}
	case reflect.Map:
		if token == json.Delim('{') {
			return d.object(v)
		}
	case reflect.Struct:
		if pair, ok := v.Addr().Interface().(pair); ok {
			if token == json.Delim('[') {
				return d.pair(pair)
			}
		} else if token == json.Delim('{') {
			return d.fields(v)
		}
	}
	return fmt.Errorf("found %s where %s was expected", describeToken(token), describeKind(v))
}

func (d decoder) slice(v reflect.Value) error {
	v.Set(reflect.MakeSlice(v.Type(), 0, 0))
	for i := 0; d.More(); i++ {
		if i == v.Cap() {
			v.Grow(1)
		}
		v.SetLen(i + 1)
		if err := d.value(v.Index(i)); err != nil {
			return at("["+strconv.Itoa(i)+"]", err)
		}
	}
	_, err := d.next()
	return err
}

func (d decoder) object(v reflect.Value) error {
	v.Set(reflect.MakeMap(v.Type()))
	for d.More() {
		key, err := d.next()
		if err != nil {
			return err
		}
		token, err := d.next()
		if err != nil {
			return err
		}
		elem := reflect.New(v.Type().Elem()).Elem()
		// The API documents null for a group with no entries, such as the
		// samples of a window without stats.
		if token != nil || elem.Kind() != reflect.Map {
			if err := d.from(token, elem); err != nil {
				return at("."+key.(string), err)
			}
		}
		v.SetMapIndex(reflect.ValueOf(key).Convert(v.Type().Key()), elem)
	}
	_, err := d.next()
	return err
}

func (d decoder) fields(v reflect.Value) error {
	fields := fieldsOf(v.Type())
	seen := make([]bool, len(fields.list))
	for d.More() {
		token, err := d.next()
		if err != nil {
			return err
		}
		key := token.(string)
		i, known := fields.byName[key]
		if !known {
			var ignored json.RawMessage
			if err := d.Decode(&ignored); err != nil {
				return at("."+key, err)
			}
			continue
		}
		if seen[i] {
			return at("."+key, errors.New("the field is repeated"))
		}
		seen[i] = true
		if token, err = d.next(); err != nil {
			return at("."+key, err)
		}
		if token == nil && fields.list[i].nullable {
			continue
		}
		if err := d.from(token, v.FieldByIndex(fields.list[i].index)); err != nil {
			return at("."+key, err)
		}
	}
	if _, err := d.next(); err != nil {
		return err
	}
	for i, field := range fields.list {
		if field.required && !seen[i] {
			return at("."+field.name, errors.New("the field is missing"))
		}
	}
	return nil
}

// pair is implemented by types the API sends as a two-element array.
type pair interface{ elements() (first, second any) }

func (d decoder) pair(p pair) error {
	first, second := p.elements()
	for i, element := range []any{first, second} {
		if !d.More() {
			return fmt.Errorf("found %d elements where 2 were expected", i)
		}
		if err := d.value(reflect.ValueOf(element).Elem()); err != nil {
			return at("["+strconv.Itoa(i)+"]", err)
		}
	}
	if d.More() {
		return errors.New("found more than 2 elements where 2 were expected")
	}
	_, err := d.next()
	return err
}

// structFields describes the JSON fields of a struct type, with those of
// embedded structs among them.
type structFields struct {
	list   []structField
	byName map[string]int
}

type structField struct {
	name     string
	index    []int
	required bool
	nullable bool
}

var fieldCache sync.Map // reflect.Type to *structFields

func fieldsOf(t reflect.Type) *structFields {
	if cached, ok := fieldCache.Load(t); ok {
		return cached.(*structFields)
	}
	fields := &structFields{byName: map[string]int{}}
	for _, f := range reflect.VisibleFields(t) {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue // an embedded struct, whose own fields are visible too
		}
		api := f.Tag.Get("api")
		pointer := f.Type.Kind() == reflect.Pointer
		fields.byName[name] = len(fields.list)
		fields.list = append(fields.list, structField{
			name:     name,
			index:    f.Index,
			required: !pointer && api == "",
			nullable: pointer || api == "nullable",
		})
	}
	cached, _ := fieldCache.LoadOrStore(t, fields)
	return cached.(*structFields)
}

// pathError says where in a document something is wrong.
type pathError struct {
	path string
	err  error
}

func (e *pathError) Error() string { return strings.TrimPrefix(e.path, ".") + ": " + e.err.Error() }
func (e *pathError) Unwrap() error { return e.err }

func at(step string, err error) error {
	if inner, ok := err.(*pathError); ok {
		inner.path = step + inner.path
		return inner
	}
	return &pathError{path: step, err: err}
}

func describeToken(token json.Token) string {
	switch token := token.(type) {
	case json.Delim:
		if token == '{' {
			return "an object"
		}
		return "an array"
	case string:
		return "text"
	case bool:
		return "a boolean"
	default:
		return "a number"
	}
}

func describeKind(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return "text"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int64, reflect.Float64:
		return "a number"
	case reflect.Slice:
		return "an array"
	default:
		if _, ok := v.Addr().Interface().(pair); ok {
			return "an array"
		}
		return "an object"
	}
}
