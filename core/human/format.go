package human

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
	version "github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/internal/tabwriter"
	"github.com/scaleway/scaleway-cli/v2/internal/terminal"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// Format renders its data as an atomic string. It checks both the formatFuncs
// registry and the Formatter, error and fmt.Stringer interfaces.
func Format(data any) (string, error) {
	value := reflect.ValueOf(data)
	if !value.IsValid() {
		return "-", nil
	}

	// A registered format function wins over every interface, at any pointer
	// level: getFormatFunc resolves pointer types itself and the registered
	// callers deref the value to the function's declared type. The ordering
	// is deliberate: without it a pointer-level Stringer would shadow a
	// value-level func (scw.Size rendered as raw bytes).
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return "-", nil
	}
	if f, ok := getFormatFunc(value.Type()); ok {
		return f(value.Interface())
	}

	// The interface checks have to walk the pointer levels: *T promotes T's
	// methods, but **T promotes nothing, so a Formatter or Stringer on a
	// doubly-wrapped value is only reachable by descending.
	for {
		if value.Kind() == reflect.Pointer && value.IsNil() {
			return "-", nil
		}

		if f, ok := reflect.TypeAssert[Formatter](value); ok {
			return f.FormatHuman()
		}

		if err, ok := reflect.TypeAssert[error](value); ok {
			return err.Error(), nil
		}

		if stringer, ok := reflect.TypeAssert[fmt.Stringer](value); ok {
			return stringer.String(), nil
		}

		if value.Kind() != reflect.Pointer {
			break
		}

		value = value.Elem()
	}

	// Sprint the leaf value, not the pointer: fmt.Sprint(*T) would print the
	// address.
	return fmt.Sprint(value.Interface()), nil
}

type Formatter interface {
	FormatHuman() (string, error)
}

// formatFuncs is the register of format functions bound to a concrete type.
// getFormatFunc resolves pointer types to their pointee's registration, so
// functions registered for T apply to T and to every pointer level above it,
// taking precedence over the Formatter interface.
var formatFuncs sync.Map

// RegisterFormatFunc binds f to the concrete type T so Format renders T
// through f. The function only formats a value; the layout (sections, fields,
// titles) stays in the Layout.
func RegisterFormatFunc[T any](f func(T) (string, error)) {
	formatFuncs.Store(reflect.TypeFor[T](), func(i any) (string, error) {
		// Accept a pointer to T as well: getFormatFunc matches a pointer to
		// the registered type, so the value can arrive wrapped while the func
		// is declared for T.
		v := reflect.ValueOf(i)
		for v.Kind() == reflect.Pointer && v.Type() != reflect.TypeFor[T]() {
			v = v.Elem()
		}

		return f(v.Interface().(T))
	})
}

type (
	EnumFormats[T comparable] map[T]EnumFormat
	EnumFormat                struct {
		Color color.Attribute
		Value string
	}
)

func RegisterEnumFormat[T comparable](formats EnumFormats[T]) {
	RegisterFormatFunc(func(v T) (string, error) {
		format, ok := formats[v]
		if !ok {
			return fmt.Sprint(v), nil
		}
		s := fmt.Sprint(v)
		if format.Value != "" {
			s = format.Value
		}

		return terminal.Style(s, format.Color), nil
	})
}

// getFormatFunc returns the format function registered for t or, when t is a
// pointer, its pointee, so a single registration covers a type and every
// pointer level above it (scw.Size and *scw.Size need no double-registration).
func getFormatFunc(t reflect.Type) (func(any) (string, error), bool) {
	for {
		if v, ok := formatFuncs.Load(t); ok {
			return v.(func(any) (string, error)), true
		}
		if t.Kind() == reflect.Pointer {
			t = t.Elem()

			continue
		}

		return nil, false
	}
}

// FormatCell renders one table cell: nil values fold into "-", a registered
// cell token or whole-value escape wins over the structural defaults — maps
// dump as sorted "key  value" lines, scalar slices inline as "[a b]" and
// composite slices as their count.
func FormatCell(v any) (string, error) {
	value := reflect.ValueOf(v)
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return "-", nil
		}
		value = value.Elem()
	}
	if (value.Kind() == reflect.Map || value.Kind() == reflect.Slice || value.Kind() == reflect.Array) &&
		value.IsNil() {
		return "-", nil
	}

	// Check for both the cell registry and the general registry.
	if f, ok := getFormatCellFunc(reflect.TypeOf(v)); ok {
		return f(value.Interface())
	}
	if _, ok := getFormatFunc(reflect.TypeOf(v)); ok {
		return Format(v)
	}

	switch value.Kind() {
	case reflect.Map:
		buffer := bytes.Buffer{}
		w := tabwriter.NewWriter(&buffer, 5, 1, 2, ' ', tabwriter.ANSIGraphicsRendition)
		mapKeys := value.MapKeys()
		sort.Slice(mapKeys, func(i, j int) bool {
			return mapKeys[i].String() < mapKeys[j].String()
		})
		for _, mapKey := range mapKeys {
			mapValue := value.MapIndex(mapKey)
			if mapValue.Kind() == reflect.Slice || mapValue.Kind() == reflect.Array {
				values := make([]string, mapValue.Len())
				for i := range mapValue.Len() {
					values[i] = fmt.Sprint(mapValue.Index(i).Interface())
				}
				sort.Strings(values)
				fmt.Fprintf(w, "%s\t%s\n", mapKey.String(), strings.Join(values, " "))
			} else {
				content, err := Format(mapValue.Interface())
				if err != nil {
					return "", err
				}
				fmt.Fprintf(w, "%s\t%s\n", mapKey.String(), content)
			}
		}
		w.Flush()

		return strings.TrimSpace(buffer.String()), nil
	case reflect.Slice, reflect.Array:
		itemType := value.Type().Elem()
		for itemType.Kind() == reflect.Pointer {
			itemType = itemType.Elem()
		}
		if itemType.Kind() == reflect.Struct || itemType.Kind() == reflect.Map ||
			itemType.Kind() == reflect.Slice {
			return strconv.Itoa(value.Len()), nil
		}

		return fmt.Sprint(value.Interface()), nil
	default:
		return Format(v)
	}
}

// formatCellFuncs is the register of cell-only format functions bound to a
// concrete type. Unlike format functions, a cell registration never escapes a
// whole value to a leaf: it only changes how the value draws inside a table
// cell, so the payload (and therefore the JSON output) is left untouched.
var formatCellFuncs sync.Map

// RegisterFormatCellFunc binds f to the concrete type T so table cells carrying T
// render through f. A cell func is the one place a renderer-specific token
// belongs (e.g. rdb's backup schedule drawn as "Enabled"/"Disabled").
// getFormatCellFunc resolves pointer types like getFormatFunc.
func RegisterFormatCellFunc[T any](f func(T) (string, error)) {
	formatCellFuncs.Store(reflect.TypeFor[T](), func(i any) (string, error) {
		// Accept a pointer to T as well, matching RegisterFormatFunc.
		v := reflect.ValueOf(i)
		for v.Kind() == reflect.Pointer && v.Type() != reflect.TypeFor[T]() {
			v = v.Elem()
		}

		return f(v.Interface().(T))
	})
}

// getFormatCellFunc returns the cell format function registered for t or, when
// t is a pointer, its pointee.
func getFormatCellFunc(t reflect.Type) (func(any) (string, error), bool) {
	for {
		if v, ok := formatCellFuncs.Load(t); ok {
			return v.(func(any) (string, error)), true
		}
		if t.Kind() == reflect.Pointer {
			t = t.Elem()

			continue
		}

		return nil, false
	}
}

// init registers the built-in format functions through the same registry as
// user-registered ones. The fmt.Sprint fallback in Format covers everything
// else, including Stringers and errors.
func init() {
	RegisterFormatFunc(func(v string) (string, error) {
		if v == "" {
			return "-", nil
		}

		return v, nil
	})
	RegisterFormatFunc(func(t time.Time) (string, error) {
		return humanize.Time(t), nil
	})
	RegisterFormatFunc(func(v scw.Size) (string, error) {
		if isIECNotation := v%1024 == 0 && v%1000 != 0; isIECNotation {
			return humanize.IBytes(uint64(v)), nil
		}

		return humanize.Bytes(uint64(v)), nil
	})
	RegisterFormatFunc(func(v scw.Duration) (string, error) {
		const (
			minutes = int64(60)
			hours   = 60 * minutes
			days    = 24 * hours
		)
		d := v.Seconds / days
		h := (v.Seconds - d*days) / hours
		m := (v.Seconds - (d*days + h*hours)) / minutes
		s := v.Seconds % 60
		res := []string(nil)
		if d != 0 {
			res = append(res, fmt.Sprintf("%d days", d))
		}
		if h != 0 {
			res = append(res, fmt.Sprintf("%d hours", h))
		}
		if m != 0 {
			res = append(res, fmt.Sprintf("%d minutes", m))
		}
		if s != 0 {
			res = append(res, fmt.Sprintf("%d seconds", s))
		}
		if v.Nanos != 0 {
			res = append(res, fmt.Sprintf("%d nanoseconds", v.Nanos))
		}
		if len(res) == 0 {
			return "0 seconds", nil
		}

		return strings.Join(res, " "), nil
	})
	// The remaining leaf formatters keep their historical output so Format
	// renders them identically.
	RegisterFormatFunc(func(sizes []scw.Size) (string, error) {
		strs := []string(nil)
		for _, size := range sizes {
			s, err := Format(size)
			if err != nil {
				return "", err
			}
			strs = append(strs, s)
		}

		return strings.Join(strs, ", "), nil
	})
	RegisterFormatFunc(func(ip net.IP) (string, error) {
		return fmt.Sprintf("%v", ip), nil
	})
	RegisterFormatFunc(func(ips []net.IP) (string, error) {
		return fmt.Sprintf("%v", ips), nil
	})
	RegisterFormatFunc(func(ip scw.IPNet) (string, error) {
		str := ip.String()
		if str == "<nil>" {
			return "-", nil
		}

		return str, nil
	})
	RegisterFormatFunc(func(v version.Version) (string, error) {
		return v.String(), nil
	})
	RegisterFormatFunc(func(v scw.JSONObject) (string, error) {
		data, err := json.Marshal(v)
		if err != nil {
			return "", err
		}

		return string(data), nil
	})
	RegisterFormatFunc(func(v []byte) (string, error) {
		return base64.StdEncoding.EncodeToString(v), nil
	})
}
