package cmd

import (
	"encoding/json"
	"testing"

	"github.com/spf13/cobra"
)

func TestTableFormatting(t *testing.T) {
	cmd := &cobra.Command{}
	registerTableFlags(cmd)
	if err := cmd.ParseFlags([]string{"--header-row=false", "--header-column", "--alternating-row-color", "clear", "--cell-fill", "2,3=#Ff0000 #112233ff", "--cell-fill", "1,1=clear", "--column-width", "1=33.33%", "--column-width", "2=auto", "--clear-cell-fills", "7,3"}); err != nil {
		t.Fatal(err)
	}
	b := map[string]any{"id": "table-1"}
	if err := prepareTables(cmd, []map[string]any{b}, false, false); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(b)
	const want = `{"id":"table-1","tableFormatting":{"alternatingRowColor":null,"cells":[{"backgroundColor":"#Ff0000 #112233ff","column":3,"row":2},{"backgroundColor":null,"column":1,"row":1}],"clearCellFills":{"columns":3,"rows":7},"columns":[{"column":1,"width":"33.33%"},{"column":2,"width":null}],"headerColumn":true,"headerRow":false}}`
	if err != nil || string(got) != want {
		t.Fatalf("%s, %v", got, err)
	}
}

func TestTableCreationAndSeparateUpdates(t *testing.T) {
	cmd := &cobra.Command{}
	registerTableFlags(cmd)
	if err := cmd.ParseFlags([]string{"--header-row"}); err != nil {
		t.Fatal(err)
	}
	b := map[string]any{"markdown": "| Name |\n| --- |\n| Ada |"}
	if err := prepareTables(cmd, []map[string]any{b}, true, false); err != nil || b["type"] != "table" {
		t.Fatalf("%v %v", b, err)
	}
	for _, test := range []struct {
		block    map[string]any
		add, mcp bool
	}{
		{map[string]any{"id": "t", "markdown": "changed"}, false, false},
		{map[string]any{"id": "t"}, false, true},
		{map[string]any{"id": "t", "rowIds": []string{"1"}}, false, false},
		{map[string]any{}, true, false},
	} {
		if err := prepareTables(cmd, []map[string]any{test.block}, test.add, test.mcp); err == nil {
			t.Errorf("accepted %+v", test)
		}
	}
}

func TestInvalidTableFlags(t *testing.T) {
	for _, flag := range []string{"--column-width=0=10%", "--column-width=1=0.00%", "--column-width=1=100px", "--cell-fill=1,2=white", "--cell-fill=1,0=clear", "--clear-cell-fills=1", "--alternating-row-color=#fff"} {
		cmd := &cobra.Command{}
		registerTableFlags(cmd)
		if err := cmd.ParseFlags([]string{flag}); err != nil {
			t.Fatal(err)
		}
		if _, err := tableFormatting(cmd); err == nil {
			t.Errorf("accepted %s", flag)
		}
	}
}
