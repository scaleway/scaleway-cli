package core

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"text/template"

	"github.com/ghodss/yaml"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-cli/v2/internal/gofields"
)

// Type defines an formatter format.
type PrinterType string

func (p *PrinterType) String() string {
	return string(*p)
}

const (
	// PrinterTypeJSON defines a JSON formatter.
	PrinterTypeJSON = PrinterType("json")

	// PrinterTypeYAML defines a YAML formatter.
	PrinterTypeYAML = PrinterType("yaml")

	// PrinterTypeHuman defines a human readable formatted formatter.
	PrinterTypeHuman = PrinterType("human")

	// PrinterTypeWide defines a human-readable formatted formatter without shrinking.
	PrinterTypeWide = PrinterType("wide")

	// PrinterTypeTemplate defines a go template to use to format output.
	PrinterTypeTemplate = PrinterType("template")

	// Option to enable pretty output on json printer.
	PrinterOptJSONPretty = "pretty"
)

type PrinterConfig struct {
	OutputFlag string
	Stdout     io.Writer
	Stderr     io.Writer

	// NoHeaders will skip headers in human output
	NoHeaders bool
}

// HumanTable supplies display rows while keeping the original result for structured output.
type HumanTable interface {
	HumanTable() any
}

type Printer struct {
	printerType PrinterType
	stdout      io.Writer
	stderr      io.Writer

	// Enable pretty print on json output
	jsonPretty bool

	// go template to use on template output
	template *template.Template

	// Allow to select specifics column in a table with human printer
	humanFields []string

	// Skip headers in human output
	noHeaders bool
}

// NewPrinter returns an initialized formatter corresponding to a given FormatterType.
func NewPrinter(config *PrinterConfig) (*Printer, error) {
	printer := &Printer{
		stdout:    config.Stdout,
		stderr:    config.Stderr,
		noHeaders: config.NoHeaders,
	}

	// First we parse OutputFlag to extract printerName and printerOpt (e.g json=pretty)
	tmp := strings.SplitN(config.OutputFlag, "=", 2)
	printerName := tmp[0]
	printerOpt := ""
	if len(tmp) > 1 {
		printerOpt = tmp[1]
	}

	// We call the correct setup method depending on the printer type
	switch printerName {
	case string(PrinterTypeHuman):
		setupHumanPrinter(printer, printerOpt)
	case string(PrinterTypeWide):
		setupWidePrinter(printer, printerOpt)
	case string(PrinterTypeJSON):
		err := setupJSONPrinter(printer, printerOpt)
		if err != nil {
			return nil, err
		}
	case string(PrinterTypeYAML):
		printer.printerType = PrinterTypeYAML
	case string(PrinterTypeTemplate):
		err := setupTemplatePrinter(printer, printerOpt)
		if err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("invalid output format: %s", printerName)
	}

	return printer, nil
}

func setupJSONPrinter(printer *Printer, opts string) error {
	printer.printerType = PrinterTypeJSON
	switch opts {
	case PrinterOptJSONPretty:
		printer.jsonPretty = true
	case "":
	default:
		return fmt.Errorf(
			"invalid option %s for json output. Valid options are: %s",
			opts,
			PrinterOptJSONPretty,
		)
	}

	return nil
}

func setupTemplatePrinter(printer *Printer, opts string) error {
	funcMap := template.FuncMap{
		"json": func(v any) string {
			b, err := json.Marshal(v)
			if err != nil {
				return fmt.Sprintf("Error: %s", err)
			}

			return string(b)
		},
	}

	printer.printerType = PrinterTypeTemplate
	if opts == "" {
		return &CliError{
			Err:     errors.New("cannot use a template output with an empty template"),
			Hint:    `Try using golang template string: scw instance server list -o template="{{ .ID }} ☜(˚▽˚)☞ {{ .Name }}"`,
			Details: `https://golang.org/pkg/text/template`,
		}
	}

	t, err := template.New("OutputFormat").Funcs(funcMap).Parse(opts)
	if err != nil {
		return err
	}
	printer.template = t

	return nil
}

func setupHumanPrinter(printer *Printer, opts string) {
	printer.printerType = PrinterTypeHuman
	if opts != "" {
		printer.humanFields = strings.Split(opts, ",")
	}
}

func setupWidePrinter(printer *Printer, opts string) {
	setupHumanPrinter(printer, opts)
	printer.printerType = PrinterTypeWide
}

func (p *Printer) Print(data any, opt *human.Layout) error {
	// No matter the printer type if data is a RawResult we should print it as is.
	if rawResult, isRawResult := data.(RawResult); isRawResult {
		_, err := p.stdout.Write(rawResult)

		return err
	}

	var err error
	switch p.printerType {
	case PrinterTypeHuman:
		err = p.printHuman(data, opt)
	case PrinterTypeWide:
		err = p.printWide(data, opt)
	case PrinterTypeJSON:
		err = p.printJSON(data)
	case PrinterTypeYAML:
		err = p.printYAML(data, false)
	case PrinterTypeTemplate:
		err = p.printTemplate(data)
	default:
		err = fmt.Errorf("unknown format: %s", p.printerType)
	}

	if err != nil {
		// if the printer itself returns an error, don't try to format it just print it
		_, err := fmt.Fprintln(p.stderr, err.Error())

		return err
	}

	return nil
}

// stream returns an emitter whose column widths and header belong to one command.
func (p *Printer) stream(layout *human.Layout) func(any) error {
	var widths []int

	return func(data any) error {
		if p.printerType == PrinterTypeYAML {
			return p.printYAML(data, true)
		}

		table, ok := data.(HumanTable)
		if !ok || (p.printerType != PrinterTypeHuman && p.printerType != PrinterTypeWide) {
			return p.Print(data, layout)
		}

		if layout == nil {
			layout = &human.Layout{}
		}
		if widths == nil && len(p.humanFields) > 0 {
			p.selectHumanFields(layout)
		}
		blocks, err := layout.Resolve(table.HumanTable())
		if err != nil {
			return err
		}
		for _, block := range blocks {
			if len(block.Rows) == 0 {
				continue
			}
			if len(block.Header) == 0 || (widths != nil && len(widths) != len(block.Header)) {
				return errors.New("expected a stream of table rows with the same columns")
			}
			block.NoHeaders = p.noHeaders || widths != nil
			if widths == nil {
				widths = block.ColumnWidths()
				// Only the columns before the last one need a fixed width.
				widths[len(widths)-1] = 0
			}
			if _, err := fmt.Fprintln(p.stdout, block.RenderTable(widths)); err != nil {
				return err
			}
		}

		return nil
	}
}

func (p *Printer) printHuman(data any, opt *human.Layout) error {
	_, isError := data.(error)

	if opt == nil {
		opt = &human.Layout{}
	}
	opt.NoHeaders = p.noHeaders

	if table, ok := data.(HumanTable); ok {
		data = table.HumanTable()
		opt.NoShrinking = true // The last column contains the log message.
	}

	if !isError {
		if len(p.humanFields) > 0 && reflect.TypeOf(data).Kind() != reflect.Slice {
			return p.printHuman(
				errors.New(
					"list of fields for human output is only supported for commands that return a list",
				),
				nil,
			)
		}

		if len(p.humanFields) > 0 {
			p.selectHumanFields(opt)
		}
	}

	str, err := human.Render(data, *opt)
	if unknownFieldErr, ok := errors.AsType[*human.UnknownFieldError](err); ok {
		return p.printHuman(&CliError{
			Err:  fmt.Errorf("unknown field '%s' in output options", unknownFieldErr.FieldName),
			Hint: "Valid fields are: " + strings.Join(unknownFieldErr.ValidFields, ", "),
		}, nil)
	}

	if err != nil {
		return err
	}

	// If human marshal return an empty string we avoid printing empty line
	if str == "" {
		return nil
	}

	if isError {
		_, err = fmt.Fprintln(p.stderr, str)
	} else {
		_, err = fmt.Fprintln(p.stdout, str)
	}

	return err
}

func (p *Printer) selectHumanFields(opt *human.Layout) {
	fields := make([]human.Field, 0, len(p.humanFields))
	for _, field := range p.humanFields {
		fields = append(fields, human.Field{Path: field})
	}
	sections := []human.Section{{Path: "", Fields: fields, Main: true}}
	for _, s := range opt.Sections {
		if !s.Main {
			sections = append(sections, s)
		}
	}
	opt.Sections = sections
}

func (p *Printer) printWide(data any, opt *human.Layout) error {
	if opt != nil {
		opt.NoShrinking = true
	} else {
		opt = &human.Layout{
			NoShrinking: true,
		}
	}

	return p.printHuman(data, opt)
}

func (p *Printer) printJSON(data any) error {
	_, implementMarshaler := data.(json.Marshaler)
	err, isError := data.(error)

	if isError && !implementMarshaler {
		data = map[string]string{
			"error": err.Error(),
		}
	}

	writer := p.stdout
	if isError {
		writer = p.stderr
	}
	opts := []json.Options{
		json.Deterministic(true),
		json.FormatNilSliceAsNull(true),
		json.FormatNilMapAsNull(true),
		jsontext.EscapeForHTML(true),
	}
	if p.jsonPretty {
		opts = append(opts, jsontext.WithIndent("  "))
	}

	// We handle special case to make sure that a nil slice is marshal as `[]`
	if reflect.TypeOf(data).Kind() == reflect.Slice && reflect.ValueOf(data).IsNil() {
		_, err := p.stdout.Write([]byte("[]\n"))

		return err
	}

	// encoding/json v2 refuses to marshal structs with no exported fields
	// (e.g. *bytes.Buffer), where v1 encoded them as {}.
	if noExportedFields(data) {
		_, err := writer.Write([]byte("{}\n"))

		return err
	}

	if err := json.MarshalWrite(writer, data, opts...); err != nil {
		return err
	}
	_, err = io.WriteString(writer, "\n")

	return err
}

// noExportedFields reports whether v (or the value it points to) is a struct with no exported fields.
func noExportedFields(v any) bool {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return false
	}
	t := rv.Type()
	for f := range t.Fields() {
		if f.PkgPath == "" {
			return false
		}
	}

	return true
}

func (p *Printer) printYAML(data any, stream bool) error {
	err, isError := data.(error)

	if isError {
		data = map[string]string{
			"error": err.Error(),
		}
	}

	writer := p.stdout
	if isError {
		writer = p.stderr
	}
	bytes, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	if stream && !isError {
		// Each emission is a separate YAML document, even for multiline messages.
		if _, err := io.WriteString(writer, "---\n"); err != nil {
			return err
		}
	}
	_, err = writer.Write(bytes)
	if err != nil {
		return err
	}

	return nil
}

func (p *Printer) printTemplate(data any) error {
	writer := p.stdout
	if _, isError := data.(error); isError {
		return p.printHuman(data, nil)
	}

	dataValue := reflect.ValueOf(data)
	switch dataValue.Type().Kind() {
	// If we have a slice of value, we apply the template for each item
	case reflect.Slice:
		for i := range dataValue.Len() {
			elemValue := dataValue.Index(i)
			err := p.template.Execute(writer, elemValue)
			if err != nil {
				return p.printHuman(&CliError{
					Err:     err,
					Message: "templating error",
					Hint: "Acceptable values are:\n  - " + strings.Join(
						gofields.ListFields(elemValue.Type()),
						"\n  - ",
					),
				}, nil)
			}
			_, err = writer.Write([]byte{'\n'})
			if err != nil {
				return err
			}
		}
	default:
		err := p.template.Execute(writer, data)
		if err != nil {
			return err
		}
		_, err = writer.Write([]byte{'\n'})
		if err != nil {
			return err
		}
	}

	return nil
}
