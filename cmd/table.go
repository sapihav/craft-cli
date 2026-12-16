package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func registerTableFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.Bool("header-row", false, "Style the first table row as a header (use =false to remove)")
	f.Bool("header-column", false, "Style the first table column as a header (use =false to remove)")
	f.String("alternating-row-color", "", "Table stripe color, optional space-separated dark color, or clear")
	f.StringArray("cell-fill", nil, "Table ROW,COLUMN=COLOR or ROW,COLUMN=clear (1-based, repeatable)")
	f.StringArray("column-width", nil, "Table COLUMN=PERCENT or COLUMN=auto (1-based, repeatable)")
	f.String("clear-cell-fills", "", "Clear fills in the top-left ROWS,COLUMNS rectangle before styling")
}

var tableColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?( #[0-9a-fA-F]{6}([0-9a-fA-F]{2})?)?$`)
var tableWidthPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?%$`)

func tableColor(s string) (any, error) {
	if s == "clear" {
		return nil, nil
	}
	if !tableColorPattern.MatchString(s) {
		return nil, fmt.Errorf("expected #RRGGBB or #RRGGBBAA, optionally followed by a dark color, or clear")
	}
	return s, nil
}

func tableIndex(s string) (uint64, error) {
	n, err := strconv.ParseUint(s, 10, 53)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("expected a positive table index, got %q", s)
	}
	return n, nil
}

func tablePair(s string) (uint64, uint64, error) {
	a, b, _ := strings.Cut(s, ",")
	r, err := tableIndex(a)
	if err != nil {
		return 0, 0, err
	}
	c, err := tableIndex(b)
	return r, c, err
}

func tableFormatting(cmd *cobra.Command) (map[string]any, error) {
	f := cmd.Flags()
	style := map[string]any{}
	for flag, key := range map[string]string{"header-row": "headerRow", "header-column": "headerColumn"} {
		if f.Changed(flag) {
			style[key], _ = f.GetBool(flag)
		}
	}
	if f.Changed("alternating-row-color") {
		s, _ := f.GetString("alternating-row-color")
		color, err := tableColor(s)
		if err != nil {
			return nil, err
		}
		style["alternatingRowColor"] = color
	}
	if f.Changed("clear-cell-fills") {
		s, _ := f.GetString("clear-cell-fills")
		r, c, err := tablePair(s)
		if err != nil {
			return nil, err
		}
		style["clearCellFills"] = map[string]any{"rows": r, "columns": c}
	}
	fills, _ := f.GetStringArray("cell-fill")
	var cells []map[string]any
	for _, fill := range fills {
		pos, value, _ := strings.Cut(fill, "=")
		r, c, err := tablePair(pos)
		if err != nil {
			return nil, err
		}
		color, err := tableColor(value)
		if err != nil {
			return nil, err
		}
		cells = append(cells, map[string]any{"row": r, "column": c, "backgroundColor": color})
	}
	if len(cells) > 0 {
		style["cells"] = cells
	}
	widths, _ := f.GetStringArray("column-width")
	var columns []map[string]any
	for _, width := range widths {
		pos, value, _ := strings.Cut(width, "=")
		c, err := tableIndex(pos)
		if err != nil {
			return nil, err
		}
		var w any
		if value != "auto" {
			if !tableWidthPattern.MatchString(value) || strings.Trim(value, "0.%") == "" {
				return nil, fmt.Errorf("expected a positive percentage or auto for column %d", c)
			}
			w = value
		}
		columns = append(columns, map[string]any{"column": c, "width": w})
	}
	if len(columns) > 0 {
		style["columns"] = columns
	}
	return style, nil
}

func prepareTables(cmd *cobra.Command, blocks []map[string]any, adding, mcp bool) error {
	style, err := tableFormatting(cmd)
	if err != nil {
		return err
	}
	if len(style) > 0 {
		if blockStdin || blockJSONFile != "" || blockJSON != "" {
			return fmt.Errorf("use tableFormatting inside JSON instead of table flags with JSON input")
		}
		b := blocks[0]
		if adding {
			if cmd.Flags().Changed("type") && b["type"] != "table" {
				return fmt.Errorf("table formatting requires --type table")
			}
			b["type"] = "table"
		}
		b["tableFormatting"] = style
	}
	for _, b := range blocks {
		_, formatted := b["tableFormatting"]
		if _, ok := b["rowIds"]; ok {
			return fmt.Errorf("rowIds is read-only, omit it from table writes")
		}
		if !formatted && b["type"] != "table" {
			continue
		}
		if mcp {
			return fmt.Errorf("use REST for table editing")
		}
		if adding {
			if b["type"] != "table" || strings.TrimSpace(payloadString(b, "markdown")) == "" {
				return fmt.Errorf("table creation requires type table and Markdown")
			}
		} else if formatted && len(b) != 2 {
			return fmt.Errorf("send tableFormatting separately with only the table id, then edit Markdown in a separate update")
		}
	}
	return nil
}

func hasTableFlags(cmd *cobra.Command) bool {
	for _, name := range []string{"header-row", "header-column", "alternating-row-color", "cell-fill", "column-width", "clear-cell-fills"} {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}
